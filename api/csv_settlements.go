package api

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/gin-gonic/gin"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
)

func WriteSettlementCSV(jobID string, settlements []*settlementBuilder, store db.Store, c *gin.Context) error {
	fmt.Println("Job upserting the transactions")
	dir := "tmp/settlements"
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		logger.Errorf("Failed to create directory: %v", err)
	}

	filePath := fmt.Sprintf("%s/%s.csv", dir, jobID)
	file, err := os.Create(filePath)
	if err != nil {
		logger.Errorf("Failed to create file path: %v", err)
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			logger.Error(err)
		}
	}(file)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{
		"merchant_id",
		"date",
		"gross",
		"fee",
		"net",
		"txn_count",
	}); err != nil {
		logger.Errorf("Failed to write csv header: %v", err)
	}

	for _, settlement := range settlements {
		row := []string{
			fmt.Sprintf("%d", settlement.MerchantID),
			settlement.Date.Format("2006-01-02 15:04:05"),
			fmt.Sprintf("%d", settlement.GrossCents),
			fmt.Sprintf("%d", settlement.FeeCents),
			fmt.Sprintf("%d", settlement.NetCents),
			fmt.Sprintf("%d", settlement.TxnCount),
		}
		if err := writer.Write(row); err != nil {
			logger.Errorf("Failed to write csv row: %v", err)
		}
	}
	err = store.UpdateResultPathJob(c, db.UpdateResultPathJobParams{
		JobID: jobID,
		ResultPath: sql.NullString{
			String: fmt.Sprintf("/%s", filePath),
			Valid:  true,
		},
	})
	if err != nil {
		logger.Errorf("Failed to update result path on job table: %v", err)
	}
	logger.Infof("Successfully wrote settlements to %s", filePath)
	return nil
}
