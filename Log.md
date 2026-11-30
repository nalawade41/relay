# Daily Tracker (Discipline wins over talent)

## Week 1 (23-29 Nov 2026): Ingest

**Goal (revised 24 Nov):** a running API accepts a valid event and rejects an invalid one, with tests. Storing events in Postgres moves to week 2, because each reading takes a full session with notes.

**Done when:**

- [x] The repo is public on GitHub, with a README paragraph saying what relay is.
- [x] One command starts the API, and its health endpoint answers.
- [ ] A valid event sent with curl is accepted.
- [ ] An invalid event is rejected with a clear error.
- [ ] Tests cover the validation and pass.
- [ ] Notes for each reading are in `reading/`.

### 23 Nov 2026 (minimum day) - 15 Min

1. Add Log.md file and record today's activity
2. Intilize the git with `git init`
3. Create git repo on github
4. Link github repo with local folder
5. Intilize go with `go mod init`
6. Verfiy the `.gitignore`
7. Push the files
8. Add README.md

### 24 Nov 2026 (normal day) - 90 Min

1. Read through Mat Ryer's first half off blog
2. Understand and take notes
3. Create reading material folder to keep the notes
4. Add README.md short paragraph about project.
5. Create review skill for claude.
6. Record in Log.md
7. Commit and Push

### 25 Nov 2026 (Worst day) - 5 Min

1. Just updated the Log.md file and committed

### 26 Nov 2026 (Very Good day) - 70 Min

1. Read thorugh notes on mat's blog
2. Added main.go with runner
3. Created config, encoder, handlers, middlweare, router, runner, server, store packages
4. Added files in above created packages
5. Added minimum code requried to build the project
6. Added `/healthz` end point and its code
7. Added code for server setup and middleware to log details
8. Added code to serve the `healthz` end point
9. Updated LOG.md

## Week 2 (30 Nov-6 Dec 2026): Database up, then the event endpoint

**Goal:** one command starts Postgres, every test runs against it, and the API accepts a valid event and rejects an invalid one. The three unticked event boxes from week 1 carry over to here. Storing the event moves to week 3.

**Done when:**

- [ ] One command starts Postgres with Docker Compose.
- [ ] No test is skipped: the database tests in `runner` run and pass, and its coverage is above 95%.
- [ ] The review has been run and its "Fix before commit" list is empty.
- [ ] A valid event sent with curl is accepted.
- [ ] An invalid event is rejected with a clear error.
- [ ] Tests cover the validation and pass.
- [ ] Notes for each reading are in `reading/`.

### 30 Nov 2026 (Very Good day) - 80 Min

1. Start the server and call `/healthz` with curl. Ticks the second box above.
2. Run `go vet ./...` and fix what it reports in `runner`. `go test` will not run that package until it is clean.
3. REad the testing helper from Mat's blog and then for test table and there usage. Still/yet to read about coverage and tools.
4. Wrote tests for the config, handler, encoder, middleware and router, runner, server, store.
5. Measured coverage per package. Target: reached 100% for all except main.
6. Apart from db ping related cases all are passing succesfully.

**Next (1 Dec, reading day):** Docker Compose, with notes in `reading/`. Read the Docker Compose Quickstart: <https://docs.docker.com/compose/gettingstarted/>. Steps 1, 2, 3, 5 and 7 are the ones relay needs (services, health checks, named volumes, inspecting a running stack). Its example uses Redis, not Postgres; read it for how Compose works. Minimum: notes on step 2.

**Then, in this order:**

1. Wed 2 Dec, build day: a Compose file that starts Postgres with a health check and a named volume. Run the two skipped tests in `runner` against it and measure coverage again. Minimum: Postgres starts with one command.
2. Thu 3 Dec, build day: run the review skill, fix what it lists under "Fix before commit", commit and push.
3. Fri 4 Dec, reading day: Mat Ryer's post from "Validating data" to "`sync.Once` to defer setup", with notes. Add notes for the testing sections already read.
4. Sat 5 Dec, build day: decide an event's fields on paper, then an endpoint that accepts an event and validates it.
5. Sun 6 Dec: check-in. Tests for the validation, and storing the event, open week 3.

**Look up if stuck (no notes needed):**

- Measuring coverage and seeing which lines are missed: <https://go.dev/blog/cover>
- The official Postgres image: its environment variables and start-up scripts: <https://github.com/docker-library/docs/blob/master/postgres/README.md>
- Waiting until a service is ready (health checks, `depends_on`): <https://docs.docker.com/compose/how-tos/startup-order/>
