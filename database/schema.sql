package database
-- Belize Public Holidays – database schema

CREATE TABLE IF NOT EXISTS holidays (
    id       SERIAL PRIMARY KEY,
    day      VARCHAR(10)  NOT NULL,   -- weekday name
    date     VARCHAR(20)  NOT NULL,   -- "Month Day" e.g. "January 1"
    year     INT          NOT NULL,
    month    INT          NOT NULL CHECK (month BETWEEN 1 AND 12),
    occasion VARCHAR(100) NOT NULL
);

-- Unique constraint: one occasion per date per year
CREATE UNIQUE INDEX IF NOT EXISTS idx_holidays_date_year
    ON holidays (date, year);

-- Seed 2026 official holidays
INSERT INTO holidays (day, date, year, month, occasion) VALUES
    ('Thursday', 'January 1',    2026, 1,  'New Year''s Day'),
    ('Thursday', 'January 15',   2026, 1,  'George Price Day'),
    ('Monday',   'March 9',      2026, 3,  'National Heroes and Benefactor Day'),
    ('Friday',   'April 3',      2026, 4,  'Good Friday'),
    ('Saturday', 'April 4',      2026, 4,  'Holy Saturday'),
    ('Monday',   'April 6',      2026, 4,  'Easter Monday'),
    ('Friday',   'May 1',        2026, 5,  'Labour Day'),
    ('Saturday', 'August 1',     2026, 8,  'Emancipation Day'),
    ('Thursday', 'September 10', 2026, 9,  'St. George''s Caye Day'),
    ('Monday',   'September 21', 2026, 9,  'Independence Day'),
    ('Monday',   'October 12',   2026, 10, 'Indigenous People''s Resistance Day'),
    ('Thursday', 'November 19',  2026, 11, 'Garifuna Settlement Day'),
    ('Friday',   'December 25',  2026, 12, 'Christmas Day'),
    ('Saturday', 'December 26',  2026, 12, 'Boxing Day')
ON CONFLICT (date, year) DO NOTHING;