# CLAUDE.md — e2e

Playwright end-to-end tests (TypeScript). Tests run against a live frontend URL.

## Common Commands

```sh
# Install dependencies
npm install

# Install the browser (only Chromium is used)
npx playwright install --with-deps chromium

# Generate API client from OpenAPI spec (needs Java; commit the result)
npm run generate:api

# Run all tests (no-auth → auth → teardown)
npm run test

# Run specific projects
npm run test:no-auth
npm run test:setup     # creates auth session (.playwright/auth/user.json)
npm run test:seed      # resets the data of the test account (depends on setup)
npm run test:auth      # main authenticated test suite (auth and profile)
npm run test:teardown  # cleanup after auth tests

# View last test report
npm run report

# Record new test with codegen
npm run codegen
```

## Configuration

- Copy `.env.example` → `.env` for local runs
- Key env vars: `E2E_APP_URL` (default: `http://localhost:3000`), `E2E_CI=true` for headless parallel mode,
  `E2E_BROWSER_CHANNEL=chrome` to use the installed Google Chrome instead of the Chromium of Playwright
- CodeBuild (`buildspec.yml`) uses the Google Chrome and the default Node.js of its image, so it installs neither

## Directory Structure

```
tests/
  no-auth/    # Tests that don't require login
  setup/      # Creates auth session (storageState)
  seed/       # Resets the data of the test account through the API
  auth/       # Authenticated feature tests
  teardown/   # Cleanup after auth tests
  helpers/    # Shared test utilities (login token, UI, cleanup)
generated/    # Auto-generated API client (do NOT edit manually)
scripts/      # generate-api-client.mjs
```

## Project Dependencies

```
no-auth  (independent)
setup    (independent)
seed     → depends on setup
auth     → depends on seed (2 tests in parallel in CI)
profile  → depends on auth (changes the user name, so it runs alone)
teardown → depends on setup
```

Auth state is stored in `.playwright/auth/user.json` and reused across authenticated projects.

## Test Data

- Tests create their data through the UI. All tests share one account, whose tables also hold the data of other users.
- `tests/helpers/cleanup.ts` has one cleanup function per feature, which deletes the data through the REST API.
  The seed runs all of them, and each test that writes data runs its own in `afterEach`.
- When a test writes data of a new feature, add a cleanup function and call it from both.
