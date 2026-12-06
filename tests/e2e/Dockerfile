# Robot Framework with RequestsLibrary, and the Docker CLI to stop and start
# containers during the tests (through the Docker socket mounted at run time).
FROM python:3.15.2-alpine3.24
RUN apk add --no-cache docker-cli
COPY requirements.txt /tmp/requirements.txt
RUN pip install --no-cache-dir -r /tmp/requirements.txt
WORKDIR /e2e
ENTRYPOINT ["robot", "--outputdir", "/e2e/results"]
# Run everything by default; pass options and the suite to run less, e.g. --include search /e2e/test_suite.robot
CMD ["/e2e/test_suite.robot"]
