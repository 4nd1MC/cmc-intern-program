CREATE TABLE IF NOT EXISTS scan_results (
    id           UUID PRIMARY KEY,
    asset_id     UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    scan_job_id  UUID NOT NULL REFERENCES scan_jobs(id) ON DELETE CASCADE,
    scan_type    VARCHAR(50) NOT NULL,
    data         JSONB NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_scan_results_asset_id ON scan_results(asset_id);
CREATE INDEX idx_scan_results_scan_job_id ON scan_results(scan_job_id);
CREATE INDEX idx_scan_results_scan_type ON scan_results(scan_type);
