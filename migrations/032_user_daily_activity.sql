CREATE TABLE IF NOT EXISTS user_daily_activity (
  activity_date DATE NOT NULL,
  user_id BIGINT NOT NULL,
  PRIMARY KEY (activity_date, user_id)
) ENGINE=InnoDB;
