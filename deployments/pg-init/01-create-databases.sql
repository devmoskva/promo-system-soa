-- deployments/pg-init/01-create-databases.sql
--
-- The postgres:16-alpine image runs every *.sql and *.sh file mounted into
-- /docker-entrypoint-initdb.d/ on its FIRST boot (when the data directory
-- is empty). That gives us a clean, race-free way to seed the three
-- per-service databases without a separate init container — which matters
-- because docker compose with --exit-code-from auto-aborts on any
-- container exit, and a one-shot init container would trigger that abort
-- as soon as it finished its job.
--
-- On subsequent boots (volume already populated), these scripts are
-- skipped; the databases persist in the mounted volume.

CREATE DATABASE users;
CREATE DATABASE posts;
CREATE DATABASE stats;
