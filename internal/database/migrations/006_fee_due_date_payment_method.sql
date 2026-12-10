-- Fees gain an optional due date and a payment method recorded when paid.
ALTER TABLE fees ADD COLUMN due_date DATE;
ALTER TABLE fees ADD COLUMN payment_method VARCHAR(20) NOT NULL DEFAULT '';
ALTER TABLE fees
    ADD CONSTRAINT fees_payment_method_check
    CHECK (payment_method IN ('', 'CASH', 'BKASH', 'BANK', 'CARD', 'OTHER'));

CREATE INDEX fees_due_date_idx ON fees (due_date);
