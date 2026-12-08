*** Settings ***
Documentation       Sessions, settings and container control used by the tests.
Library             RequestsLibrary
Library             Process


*** Variables ***
${API_URL}              %{API_URL=http://book-review-api:8080}
${NGINX_URL}            %{NGINX_URL=http://nginx:8080}
${WIREMOCK_URL}         %{WIREMOCK_URL=http://wiremock:8080}
${RABBITMQ_URL}         %{RABBITMQ_URL=http://rabbitmq:15672}
${RABBITMQ_USER}        %{RABBITMQ_USER=guest}
${RABBITMQ_PASSWORD}    %{RABBITMQ_PASSWORD=guest}
${RABBITMQ_CONTAINER}   %{RABBITMQ_CONTAINER=book-review-e2e-rabbitmq-1}


*** Keywords ***
Open Sessions
    [Documentation]    Sessions for the API, nginx in front of it, the WireMock admin API and the
    ...    RabbitMQ management API. The API and nginx sessions never retry on their own:
    ...    otherwise a GET answered 503 with Retry-After would be sent again after the wait,
    ...    and the tests would not see the answer the client got.
    Create Session    api    ${API_URL}    max_retries=0
    Create Session    nginx    ${NGINX_URL}    max_retries=0
    Create Session    wiremock    ${WIREMOCK_URL}
    ${credentials}=    Create List    ${RABBITMQ_USER}    ${RABBITMQ_PASSWORD}
    Create Session    rabbitmq    ${RABBITMQ_URL}    auth=${credentials}

Container Health Should Be
    [Documentation]    Checks the Docker health status of a container, through the Docker socket.
    [Arguments]    ${container}    ${expected}
    ${result}=    Run Process    docker    inspect    --format    {{.State.Health.Status}}    ${container}
    Should Be Equal As Integers    ${result.rc}    0    msg=docker inspect failed: ${result.stderr}
    Should Be Equal    ${result.stdout}    ${expected}

Stop Container
    [Arguments]    ${container}
    ${result}=    Run Process    docker    stop    ${container}
    Should Be Equal As Integers    ${result.rc}    0    msg=docker stop failed: ${result.stderr}

Start Container And Wait Until Healthy
    [Arguments]    ${container}
    ${result}=    Run Process    docker    start    ${container}
    Should Be Equal As Integers    ${result.rc}    0    msg=docker start failed: ${result.stderr}
    Wait Until Keyword Succeeds    90s    1s    Container Health Should Be    ${container}    healthy
