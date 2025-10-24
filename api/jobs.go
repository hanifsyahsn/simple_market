package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/gin-gonic/gin"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
	"github.com/hanifsyahsn/simple_market/util"
)

type jobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

var jobsContexts = struct {
	sync.Mutex
	m map[string]context.CancelFunc
}{m: make(map[string]context.CancelFunc)}

type createJobRequest struct {
	From string `json:"from" binding:"required"`
	To   string `json:"to" binding:"required"`
}

func (server *Server) createJob(c *gin.Context) {
	var req createJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	uniqueRunId := fmt.Sprintf("job_%d", util.RandomInt(1, 1<<63-1))
	generatedTime := time.Now().UTC()
	arg := db.CreateJobParams{
		JobID:     uniqueRunId,
		Status:    "QUEUED",
		Progress:  0,
		Processed: 0,
		Total:     0,
	}
	job, err := server.store.CreateJob(c, arg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	jobsContexts.Lock()
	jobsContexts.m[job.JobID] = cancel
	jobsContexts.Unlock()

	go func() {
		fmt.Println("Job accepted")
		server.generateSettlementFromJob(c, job.JobID, generatedTime, ctx, req)
	}()

	c.JSON(http.StatusAccepted, jobResponse{
		JobID:  job.JobID,
		Status: job.Status,
	})
}

type settlementBuilder struct {
	MerchantID  int64     `json:"merchant_id"`
	Date        time.Time `json:"date"`
	GrossCents  int64     `json:"gross_cents"`
	FeeCents    int64     `json:"fee_cents"`
	NetCents    int64     `json:"net_cents"`
	TxnCount    int64     `json:"txn_count"`
	GeneratedAt time.Time `json:"generated_at"`
	UniqueRunID string    `json:"unique_run_id"`
}

func (server *Server) generateSettlementFromJob(c *gin.Context, uniqueRunID string, generateTime time.Time, ctx context.Context, req createJobRequest) {
	fmt.Println("Job gathering all transactions")
	workers := server.config.Workers
	batch := server.config.GatherBatch
	jobs := make(chan db.ListTransactionsByDateParams)
	results := make(chan []db.Transaction)
	var wg sync.WaitGroup

	err := server.store.UpdateJobStatus(c, db.UpdateJobStatusParams{
		JobID:  uniqueRunID,
		Status: "RUNNING",
	})
	if err != nil {
		logger.Errorf("Something went wrong, %v", err)
	}

	go func() {
		defer close(jobs)
		offset := int64(0)
		select {
		case <-ctx.Done():
			return
		default:
			for {
				select {
				case <-ctx.Done():
					return
				default:
					from, err := time.Parse("2006-01-02", req.From)
					if err != nil {
						logger.Errorf("Something went wrong, %v", err)
						return
					}
					to, err := time.Parse("2006-01-02", req.To)
					if err != nil {
						logger.Errorf("Something went wrong, %v", err)
						return
					}
					job := db.ListTransactionsByDateParams{
						Limit:    int32(batch),
						Offset:   int32(offset),
						Status:   "paid",
						PaidAt:   from,
						PaidAt_2: to,
					}
					lenTransfer, err := server.store.CountTransactions(c, "paid")
					if err != nil {
						logger.Errorf("Something went wrong at job %s, err: %v", uniqueRunID, err)
					}
					if offset >= lenTransfer {
						return
					}
					jobs <- job
					offset += batch
				}
			}
		}
	}()

	for i := int32(0); i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
					transfers, err := server.store.ListTransactionsByDate(c, job)
					if err != nil {
						logger.Errorf("Something went wrong at job %s, err: %v", uniqueRunID, err)
						continue
					}
					if len(transfers) > 0 {
						results <- transfers
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	m := make(map[string]*settlementBuilder)

	for res := range results {
		for _, data := range res {
			date := data.PaidAt.Format("2006-01-02")
			key := fmt.Sprintf("%d|%s", data.MerchantID, date)

			if found, ok := m[key]; ok {
				found.GrossCents += data.AmountCents
				found.FeeCents += data.FeeCents
				found.NetCents += data.AmountCents - data.FeeCents
				found.TxnCount++
			} else {
				dateTime, err := time.Parse("2006-01-02", date)
				if err != nil {
					logger.Errorf("Something went wrong at job %s, err: %v", uniqueRunID, err)
				}
				m[key] = &settlementBuilder{
					MerchantID:  data.MerchantID,
					TxnCount:    1,
					GeneratedAt: generateTime,
					NetCents:    data.AmountCents - data.FeeCents,
					FeeCents:    data.FeeCents,
					GrossCents:  data.AmountCents,
					UniqueRunID: uniqueRunID,
					Date:        dateTime,
				}
			}
		}
	}
	fmt.Println("Gathering all transactions is done")
	server.upsertSettlementFromJob(c, m, uniqueRunID, ctx)

}

func (server *Server) upsertSettlementFromJob(c *gin.Context, result map[string]*settlementBuilder, uniqueRunID string, ctx context.Context) {
	fmt.Println("Job upserting the transactions")
	workers := server.config.Workers
	batch := server.config.UpsertBatch
	jobs := make(chan db.UpsertSettlementsParams)
	initialLen := len(result)
	var wg sync.WaitGroup
	for i := int32(0); i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
					err := server.store.UpsertSettlements(c, job)
					if err != nil {
						logger.Errorf("Something went wrong, %v", err)
					}
				}

			}
		}()
	}

	var settlements []*settlementBuilder

	go func() {
		defer close(jobs)
		for len(result) > 0 {
			select {
			case <-ctx.Done():
				return
			default:
				var settlementsTemp []*settlementBuilder
				count := int64(0)
				for k, data := range result {
					settlements = append(settlements, data)
					settlementsTemp = append(settlementsTemp, data)
					delete(result, k)
					count++
					if count >= batch {
						break
					}
				}

				err := server.store.UpdateJob(c, db.UpdateJobParams{
					JobID:     uniqueRunID,
					Status:    "RUNNING",
					Processed: int64(initialLen - len(result)),
					Total:     int64(initialLen),
					Progress:  ((int64(initialLen - len(result))) / int64(initialLen)) * 100,
				})
				if err != nil {
					logger.Errorf("Something went wrong, %v", err)
				}

				if len(settlementsTemp) == 0 {
					return
				}

				param := db.UpsertSettlementsParams{
					Column1: make([]int64, len(settlementsTemp)),
					Column2: make([]time.Time, len(settlementsTemp)),
					Column3: make([]int64, len(settlementsTemp)),
					Column4: make([]int64, len(settlementsTemp)),
					Column5: make([]int64, len(settlementsTemp)),
					Column6: make([]int64, len(settlementsTemp)),
					Column7: make([]time.Time, len(settlementsTemp)),
					Column8: make([]string, len(settlementsTemp)),
				}

				for i, settlement := range settlementsTemp {
					param.Column1[i] = settlement.MerchantID
					param.Column2[i] = settlement.Date
					param.Column3[i] = settlement.GrossCents
					param.Column4[i] = settlement.FeeCents
					param.Column5[i] = settlement.NetCents
					param.Column6[i] = settlement.TxnCount
					param.Column7[i] = settlement.GeneratedAt
					param.Column8[i] = settlement.UniqueRunID
				}

				jobs <- param
			}
		}
	}()

	wg.Wait()
	select {
	case <-ctx.Done():
		return
	default:
		fmt.Println("Upsert operation is done")
		downloadURL := fmt.Sprintf("/downloads/%s.csv", uniqueRunID)
		err := server.store.UpdateJobOnFinished(c, db.UpdateJobOnFinishedParams{
			JobID:       uniqueRunID,
			Status:      "DONE",
			DownloadUrl: sql.NullString{String: downloadURL, Valid: true},
		})
		if err != nil {
			logger.Errorf("Something went wrong, %v", err)
		}

		err = WriteSettlementCSV(uniqueRunID, settlements, server.store, c)
		if err != nil {
			logger.Errorf("Something went wrong, %v", err)
		}
	}
}

type getJob struct {
	JobID string `uri:"id" binding:"required"`
}

type getJobResponse struct {
	ID          int32  `json:"id"`
	JobID       string `json:"job_id"`
	Status      string `json:"status"`
	Progress    int64  `json:"progress"`
	Processed   int64  `json:"processed"`
	Total       int64  `json:"total"`
	DownloadUrl string `json:"download_url,omitempty"`
}

func (server *Server) getJob(c *gin.Context) {
	var job getJob
	err := c.BindUri(&job)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := server.store.GetJob(c, job.JobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	responseBody := &getJobResponse{
		ID:        res.ID,
		JobID:     res.JobID,
		Status:    res.Status,
		Progress:  res.Progress,
		Processed: res.Processed,
		Total:     res.Total,
	}
	if res.DownloadUrl.Valid {
		responseBody.DownloadUrl = res.DownloadUrl.String
	}
	c.JSON(http.StatusOK, responseBody)
}

type cancelJobRequest struct {
	JobID string `uri:"id" binding:"required"`
}

func (server *Server) cancelJob(c *gin.Context) {
	var jobRequest cancelJobRequest
	err := c.BindUri(&jobRequest)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job, err := server.store.GetJob(c, jobRequest.JobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if job.Status == "DONE" {
		c.JSON(http.StatusNotAcceptable, gin.H{"error": "Completed job cannot be cancelled"})
		return
	}

	jobsContexts.Lock()
	cancel, ok := jobsContexts.m[jobRequest.JobID]
	jobsContexts.Unlock()

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found or already finished"})
		return
	}

	cancel()

	err = server.store.UpdateJobStatus(c, db.UpdateJobStatusParams{
		JobID:  jobRequest.JobID,
		Status: "CANCELED",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"job_id": jobRequest.JobID, "status": "CANCELED"})
}
