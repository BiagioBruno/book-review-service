# One entry point for the common tasks on Windows. Run '.\run.ps1 help' for the list.
# The same commands as run.sh. Only Docker is needed: tests and lint run in containers too.
# Works with Windows PowerShell 5.1 and PowerShell 7.
param(
    [Parameter(Position = 0)] [string] $Command = "help",
    # Extra arguments: for e2e, Robot Framework options; for load, the scenario and JMeter options.
    [Parameter(Position = 1, ValueFromRemainingArguments = $true)] [string[]] $ExtraArgs = @()
)
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

$Projects = @("book-review-api", "book-review-enricher")
$Queues = @("enrich-review", "enrich-review.fetch", "enrich-review.retry.30s", "enrich-review.retry.2m",
    "enrich-review.retry.10m", "enrich-review.retry.1h", "enrich-review.dlq")
$GoImage = "golang:1.27.4"
$LintImage = "golangci/golangci-lint:v2.15.0"
$E2E = @("compose", "-p", "book-review-e2e", "-f", "docker-compose.yaml", "-f", "docker-compose.e2e.yaml")
$Load = @("compose", "-p", "book-review-load", "-f", "docker-compose.yaml", "-f", "docker-compose.load.yaml")
# Runs SQL in the MariaDB container as the application user.
$MariaDB = 'MYSQL_PWD=$MARIADB_PASSWORD mariadb -u$MARIADB_USER $MARIADB_DATABASE'

# Runs docker with the given arguments and stops the script if it fails.
function Invoke-Docker {
    & docker @args
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

function Start-Stack {
    Invoke-Docker compose up -d --build --wait
    Write-Host ""
    Write-Host "API:              http://localhost:8080 (try it with .\client.ps1)"
    Write-Host "RabbitMQ console: http://localhost:15672 (credentials in .env)"
}

function Import-Seed {
    # Copied into the container, so the file reaches MariaDB unchanged whatever the console encoding.
    Invoke-Docker compose cp tests/sample-data.sql mariadb:/tmp/sample-data.sql
    Invoke-Docker compose exec -T mariadb sh -c "$MariaDB < /tmp/sample-data.sql"
    Write-Host "Sample data loaded: 10 books, 15 reviews. Try .\client.ps1, review 01934b00-0000-7000-8000-000000000001"
}

function Clear-Data {
    "DELETE FROM book_reviews; DELETE FROM outbox_messages; DELETE FROM cached_books;" |
        & docker compose exec -T mariadb sh -c $MariaDB
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    foreach ($queue in $Queues) {
        Invoke-Docker compose exec -T rabbitmq rabbitmqctl -q purge_queue $queue | Out-Null
    }
    Write-Host "Database tables and RabbitMQ queues emptied."
}

# Runs a command in a Go container, in the src folder of a project. Named
# volumes keep downloaded modules and build results between runs.
function Invoke-InGoContainer {
    param([string] $Image, [string] $Project, [string[]] $Arguments)
    Invoke-Docker run --rm `
        -v "${PWD}:/work" -v book-review-go-modules:/go -v book-review-go-build:/root/.cache `
        -v /var/run/docker.sock:/var/run/docker.sock `
        -w "/work/$Project/src" $Image @Arguments
}

function Test-Unit {
    foreach ($project in $Projects) {
        Write-Host "== ${project}: unit tests"
        Invoke-InGoContainer $GoImage $project @("go", "test", "-race", "./...")
    }
}

function Test-Integration {
    foreach ($project in $Projects) {
        Write-Host "== ${project}: unit and integration tests"
        Invoke-InGoContainer $GoImage $project @("go", "test", "-race", "-count=1", "-tags", "integration", "./...")
    }
}

function Invoke-Lint {
    foreach ($project in $Projects) {
        Write-Host "== ${project}: golangci-lint"
        Invoke-InGoContainer $LintImage $project @("golangci-lint", "run", "./...")
    }
}

function Test-E2E {
    # robot is not started by up, so up --build would not build it.
    Invoke-Docker @E2E build robot
    Invoke-Docker @E2E up -d --build --wait
    if ($ExtraArgs.Count -gt 0) {
        & docker @E2E run --rm robot @ExtraArgs /e2e/test_suite.robot
    } else {
        & docker @E2E run --rm robot
    }
    $status = $LASTEXITCODE
    Invoke-Docker @E2E down -v
    Write-Host "Reports: tests/e2e/results/report.html and tests/e2e/results/log.html"
    exit $status
}

# Starts a separate stack with WireMock in place of Open Library, runs one
# JMeter scenario against it, checks that every accepted review was processed,
# and removes the stack. Extra arguments go to JMeter, e.g. -Jschedule=...
function Test-Load {
    $scenario = if ($ExtraArgs.Count -gt 0) { $ExtraArgs[0] } else { "" }
    $jmeterArgs = @($ExtraArgs | Select-Object -Skip 1)
    $granularity = 10000
    $outage = 0
    switch ($scenario) {
        "one-hour" { $jmeter = @("jmeter", "-n", "-t", "one-hour.jmx"); $granularity = 60000 }
        "rabbitmq-outage" { $jmeter = @("jmeter", "-n", "-t", "rabbitmq-outage.jmx"); $outage = 120 }
        # The kind of traffic comes next, mixed by default. The steps and the
        # criteria are in tests/load/stress-test.conf.
        "stress-test" {
            $traffic = "mixed"
            if ($jmeterArgs.Count -gt 0 -and $jmeterArgs[0] -in @("mixed", "reads", "writes")) {
                $traffic = $jmeterArgs[0]
                $jmeterArgs = @($jmeterArgs | Select-Object -Skip 1)
            }
            $scenario = "stress-test-$traffic"
            $jmeter = @("--entrypoint", "sh", "jmeter", "stress-test.sh", $traffic)
        }
        default {
            Write-Host "Usage: .\run.ps1 load one-hour|rabbitmq-outage|stress-test [mixed|reads|writes] [jmeter args]"
            exit 1
        }
    }
    $results = "results/$scenario"
    if (Test-Path "tests/load/$results") { Remove-Item -Recurse -Force "tests/load/$results" }
    New-Item -ItemType Directory -Force "tests/load/$results" | Out-Null
    $env:LOAD_SCENARIO = $scenario
    $env:RABBITMQ_OUTAGE_AT = "$outage"

    # jmeter is not started by up, so up --build would not build it.
    Invoke-Docker @Load build jmeter
    Invoke-Docker @Load up -d --build --wait
    # Books and reviews stored before the test, as if the service had been running for a while.
    Invoke-Docker @Load cp tests/load/load-data.sql mariadb:/tmp/load-data.sql
    Invoke-Docker @Load exec -T mariadb sh -c "$MariaDB < /tmp/load-data.sql"
    Invoke-Docker @Load up -d observer
    & docker @Load run --rm @jmeter @jmeterArgs `
        "-Jjmeter.reportgenerator.overall_granularity=$granularity" `
        -l "$results/results.jtl" -j "$results/jmeter.log" -e -o "$results/report"
    $status = $LASTEXITCODE
    Invoke-Docker @Load stop observer
    & docker @Load run --rm --entrypoint sh -e "SCENARIO=$scenario" observer /load/check.sh
    if ($LASTEXITCODE -ne 0) { $status = $LASTEXITCODE }
    Invoke-Docker @Load --profile load down -v
    Write-Host "Result: tests/load/$results/result.txt, JMeter report: tests/load/$results/report/index.html"
    exit $status
}

function Show-Help {
    Write-Host @"
Usage: .\run.ps1 <command>

  up                 build and start everything (API on http://localhost:8080)
  down               stop everything, keeping the data
  reset              stop everything and delete the data (the schema is created again on the next up)
  seed               load sample books and reviews into the running stack (no Open Library calls)
  clean              empty the database tables and the RabbitMQ queues; containers keep running
  test               unit tests of both services
  test-integration   unit and integration tests (they start their own MariaDB and RabbitMQ)
  e2e [robot args]   end-to-end tests with Robot Framework, Open Library replaced by WireMock
  load <scenario>    load test with JMeter, Open Library replaced by WireMock; scenarios:
                       stress-test [mixed|reads|writes]
                                         a fixed rate of requests, raised in steps until the service cannot
                                         keep up (settings in tests/load/stress-test.conf, about 10 minutes)
                       one-hour          1100 requests per second of mixed traffic for one hour
                       rabbitmq-outage   the same for 6 minutes, RabbitMQ stopped for 1 minute after 2
  lint               golangci-lint on both services
  help               show this list

Only Docker is needed. To try the API, use .\client.ps1.
"@
}

switch ($Command) {
    "up" { Start-Stack }
    "down" { Invoke-Docker compose down }
    "reset" { Invoke-Docker compose down -v }
    "seed" { Import-Seed }
    "clean" { Clear-Data }
    "test" { Test-Unit }
    "test-integration" { Test-Integration }
    "e2e" { Test-E2E }
    "load" { Test-Load }
    "lint" { Invoke-Lint }
    "help" { Show-Help }
    default {
        Write-Host "Unknown command: $Command"
        Show-Help
        exit 1
    }
}
