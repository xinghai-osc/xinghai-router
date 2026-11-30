create index if not exists request_logs_request_id_prefix_idx
  on request_logs using spgist (request_id);
