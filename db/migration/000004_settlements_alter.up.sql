ALTER TABLE settlements
ADD CONSTRAINT settlements_merchant_date_unique
UNIQUE (merchant_id, date);