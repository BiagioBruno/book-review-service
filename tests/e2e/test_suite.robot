*** Settings ***
Documentation       End-to-end tests of the book review service. The whole system runs in
...                 Docker, with Open Library replaced by WireMock, and the tests use it only
...                 through its HTTP API, as a client would. Each test is tagged with its area
...                 (environment, reviews, search, concurrency, resilience, limits), so one area
...                 can be run alone with --include. Most tests call the API directly; the limits
...                 tests go through nginx, which is where clients are limited.
Resource            resources/api.resource
Resource            resources/openlibrary.resource
Suite Setup         Open Sessions


*** Test Cases ***
# Environment: the test system is ready before the real scenarios run.

API Is Healthy
    [Tags]    environment
    [Documentation]    The API answers and sees both MariaDB and RabbitMQ.
    ${response}=    GET On Session    api    /healthz    expected_status=200
    Should Be Equal    ${response.json()}[status]    ok

WireMock Is Ready
    [Tags]    environment
    [Documentation]    WireMock, which replaces Open Library, accepts admin requests.
    GET On Session    wiremock    /__admin/health    expected_status=200

Robot Can See The Containers
    [Tags]    environment
    [Documentation]    The Docker socket works, so tests can stop and start RabbitMQ.
    Container Health Should Be    ${RABBITMQ_CONTAINER}    healthy

# Reviews: creating and reading reviews, the book cache and input validation.

Review Is Completed With The Book Data
    [Tags]    reviews
    [Documentation]    A new review is accepted at once with 202 and a Location header, answers 202
    ...    with Retry-After while the enricher works, then 200 with the review and all the
    ...    book data fetched from Open Library: title, authors with dates, subjects,
    ...    description and cover. The text is stored without surrounding spaces.
    ${work_id}=    New Work ID
    ${work}=    Work    The Adventures of Sherlock Holmes    OL161167A
    ${check}=    Reply    200    ${work}
    ${slow_fetch}=    Reply    200    ${work}    delay=2000
    Work Answers    ${work_id}    ${check}    ${slow_fetch}
    Author Exists    OL161167A    Arthur Conan Doyle    1859-05-22

    ${body}=    Create Dictionary    id=${work_id}    review=${SPACE}${SPACE}Great stories${SPACE}${SPACE}    score=${9}
    ${created}=    Post Review    ${body}
    Should Be Equal As Integers    ${created.status_code}    202
    Should Be Equal    ${created.json()}[status]    processing
    ${id}=    Set Variable    ${created.json()}[id]
    Should Be Equal    ${created.headers}[Location]    /review/${id}

    ${processing}=    Review Should Answer    ${id}    202
    Should Not Be Empty    ${processing.headers}[Retry-After]

    ${done}=    Wait Until Review Answers    ${id}    200
    ${review}=    Set Variable    ${done.json()}
    Should Be Equal    ${review}[status]    completed
    Should Be Equal    ${review}[review]    Great stories
    Should Be Equal As Integers    ${review}[score]    9
    Should Be Equal    ${review}[book][id]    ${work_id}
    Should Be Equal    ${review}[book][title]    The Adventures of Sherlock Holmes
    Should Be Equal    ${review}[book][authors][0][name]    Arthur Conan Doyle
    Should Be Equal    ${review}[book][authors][0][birth_date]    1859-05-22
    Should Be Equal    ${review}[book][description]    Twelve stories.
    Should Be Equal    ${review}[book][cover_url]    https://covers.openlibrary.org/b/id/6717853-M.jpg
    Length Should Be    ${review}[book][subjects]    2

Second Review Of A Book Uses The Stored Copy
    [Tags]    reviews
    [Documentation]    Once a book has been fetched, it is kept in the database. A second review
    ...    of the same book is accepted and completed without any call to Open Library.
    ${work_id}=    New Work ID
    Book Exists    ${work_id}
    ${first}=    Create Review    ${work_id}    First
    Wait Until Review Answers    ${first}    200
    ${calls}=    Calls To Open Library    /works/${work_id}.json

    ${second}=    Create Review    ${work_id}    Second
    Wait Until Review Answers    ${second}    200
    Open Library Should Have Been Called    /works/${work_id}.json    ${calls}

Unknown Book Is Rejected
    [Tags]    reviews
    [Documentation]    A well-formed work ID that Open Library does not know is rejected with 422,
    ...    blaming the id field.
    ${work_id}=    New Work ID
    ${body}=    Create Dictionary    id=${work_id}    review=Nice    score=${5}
    ${response}=    Post Review    ${body}
    Should Be A Problem    ${response}    422    id    no Open Library work with this ID

Edition ID Is Rejected Without Calling Open Library
    [Tags]    reviews
    [Documentation]    Open Library also has edition IDs (ending in M). Reviews are about works, so
    ...    an edition ID is rejected with 422 by the format check alone, without any call.
    ${body}=    Create Dictionary    id=OL7353617M    review=Nice    score=${5}
    ${response}=    Post Review    ${body}
    Should Be A Problem    ${response}    422    id
    Open Library Should Have Been Called    /works/OL7353617M.json    0

Invalid Fields Are Rejected
    [Tags]    reviews
    [Documentation]    Every invalid field gives 422 with the field to fix, and nothing is saved.
    [Template]    Field Should Be Rejected
    score    ${0}       A good book       must be between 1 and 10
    score    ${11}      A good book       must be between 1 and 10
    review   ${5}       ${EMPTY}          must not be empty
    review   ${5}       ${SPACE * 3}      must not be empty
    review   ${5}       ${{"x" * 5001}}    must be at most 5000 characters

Malformed Requests Are Rejected
    [Tags]    reviews
    [Documentation]    A body that is not JSON, or has a field of the wrong type, gives 400. A body
    ...    over the size limit gives 413. An unknown review ID gives 404.
    ${not_json}=    POST On Session    api    /review    data={"id":    headers=${{{"Content-Type": "application/json"}}}    expected_status=anything
    Should Be A Problem    ${not_json}    400
    ${wrong_type}=    Post Review    ${{{"id": "OL1W", "review": "x", "score": "ten"}}}
    Should Be A Problem    ${wrong_type}    400    score    has the wrong type
    ${too_large}=    Post Review    ${{{"id": "OL1W", "review": "x" * 70000, "score": 5}}}
    Should Be A Problem    ${too_large}    413
    ${missing}=    Get Review    0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b
    Should Be A Problem    ${missing}    404

Review Can Be Deleted
    [Tags]    reviews
    [Documentation]    A completed review is deleted with 204, and then answers 404.
    ${work_id}=    New Work ID
    Book Exists    ${work_id}
    ${id}=    Create Review    ${work_id}
    Wait Until Review Answers    ${id}    200
    DELETE On Session    api    /review/${id}    expected_status=204
    Review Should Answer    ${id}    404

# Search: searching books on Open Library through the API.

Search Returns Works With Pagination
    [Tags]    search
    [Documentation]    The API forwards the query to Open Library and returns one page of works,
    ...    with their ID, title, authors, cover and first publication year. Results that are
    ...    not works (such as editions) are left out. With 21 results and 20 per page, the
    ...    first page has a next page and the second does not.
    Search Answers    sherlock    1    21
    Search Answers    sherlock    2    21

    ${first}=    GET On Session    api    /book/search    params=q=sherlock    expected_status=200
    Should Be Equal As Integers    ${first.json()}[count]    21
    Should Be Equal As Integers    ${first.json()}[page]    1
    Should Be True    ${first.json()}[has_next]
    Length Should Be    ${first.json()}[results]    1
    ${book}=    Set Variable    ${first.json()}[results][0]
    Should Be Equal    ${book}[id]    OL262421W
    Should Be Equal    ${book}[title]    The Adventures of Sherlock Holmes
    Should Be Equal    ${book}[authors][0]    Arthur Conan Doyle
    Should Be Equal    ${book}[cover_url]    https://covers.openlibrary.org/b/id/6717853-M.jpg
    Should Be Equal As Integers    ${book}[first_publish_year]    1892

    ${second}=    GET On Session    api    /book/search    params=q=sherlock&page=2    expected_status=200
    Should Not Be True    ${second.json()}[has_next]

Invalid Search Is Rejected
    [Tags]    search
    [Documentation]    A missing or blank query, or a page below 1, gives 400 with the parameter
    ...    to fix, without calling Open Library.
    ${missing}=    GET On Session    api    /book/search    expected_status=anything
    Should Be A Problem    ${missing}    400    q    must not be empty
    ${blank}=    GET On Session    api    /book/search    params=q=%20%20    expected_status=anything
    Should Be A Problem    ${blank}    400    q    must not be empty
    ${page}=    GET On Session    api    /book/search    params=q=sherlock&page=0    expected_status=anything
    Should Be A Problem    ${page}    400    page

# Concurrency: requests that arrive while a review is still being processed. In these
# tests Open Library answers the enricher slowly, so there is time to act on the review.

Update While Processing Is Kept
    [Tags]    concurrency
    [Documentation]    A PUT while the review is processing succeeds, and the enricher does not
    ...    overwrite it: the completed review shows the new text and score with the book data.
    ${work_id}=    Slow Book
    ${id}=    Create Review    ${work_id}    Draft    3
    ${changes}=    Create Dictionary    review=Final    score=${10}
    PUT On Session    api    /review/${id}    json=${changes}    expected_status=200

    ${done}=    Wait Until Review Answers    ${id}    200
    Should Be Equal    ${done.json()}[review]    Final
    Should Be Equal As Integers    ${done.json()}[score]    10
    Should Be Equal    ${done.json()}[book][title]    Book

Delete While Processing Stays Deleted
    [Tags]    concurrency
    [Documentation]    A DELETE while the review is processing succeeds with 204. When the enricher
    ...    finishes its work, it finds no review and does not bring it back.
    ${work_id}=    Slow Book
    ${id}=    Create Review    ${work_id}
    DELETE On Session    api    /review/${id}    expected_status=204
    Sleep    4s    reason=the enricher finishes fetching the book in the meantime
    Review Should Answer    ${id}    404

Slow Fetches Do Not Hold Up Reviews Of Stored Books
    [Tags]    concurrency
    [Documentation]    Books that must be fetched from Open Library go to a queue of their own, with
    ...    two workers. While three new books take 8 seconds each to arrive, a review of a book
    ...    already stored is completed at once; the new ones are completed later.
    ${stored}=    New Work ID
    Book Exists    ${stored}
    ${first}=    Create Review    ${stored}
    Wait Until Review Answers    ${first}    200

    @{slow_reviews}=    Create List
    FOR    ${i}    IN RANGE    3
        ${work_id}=    New Work ID
        ${work}=    Work    Book
        ${check}=    Reply    200    ${work}
        ${slow}=    Reply    200    ${work}    delay=8000
        Work Answers    ${work_id}    ${check}    ${slow}
        ${id}=    Create Review    ${work_id}
        Append To List    ${slow_reviews}    ${id}
    END
    Sleep    1s    reason=both fetch workers are waiting for Open Library by now

    ${second}=    Create Review    ${stored}
    Wait Until Review Answers    ${second}    200    timeout=3s
    Review Should Answer    ${slow_reviews}[0]    202
    FOR    ${id}    IN    @{slow_reviews}
        Wait Until Review Answers    ${id}    200    timeout=30s
    END

Book Removed Before Enrichment Fails The Review
    [Tags]    concurrency
    [Documentation]    Open Library confirms the book when the review is created, but no longer has
    ...    it when the enricher fetches it. The review ends as failed: GET answers 422 with
    ...    the review ID and the reason.
    ${work_id}=    New Work ID
    ${work}=    Work    Soon gone
    ${found}=    Reply    200    ${work}
    ${gone}=    Reply    404
    Work Answers    ${work_id}    ${found}    ${gone}
    ${id}=    Create Review    ${work_id}

    ${failed}=    Wait Until Review Answers    ${id}    422
    Should Be Equal    ${failed.json()}[id]    ${id}
    Should Be Equal    ${failed.json()}[reason]    book not found on Open Library

Book Change Is Rejected
    [Tags]    concurrency
    [Documentation]    A PUT cannot move a review to another book: 422 on the id field.
    ${work_id}=    New Work ID
    Book Exists    ${work_id}
    ${id}=    Create Review    ${work_id}
    ${changes}=    Create Dictionary    id=OL1W    review=Other    score=${5}
    ${response}=    PUT On Session    api    /review/${id}    json=${changes}    expected_status=anything
    Should Be A Problem    ${response}    422    id    the book of a review cannot be changed

# Resilience: what happens when Open Library or RabbitMQ fail, and when a message is corrupt.

Circuit Breaker Protects The API From A Failing Open Library
    [Tags]    resilience
    [Documentation]    After 5 errors in a row from Open Library (each search gets a 502), the API
    ...    stops calling it and answers 503 with Retry-After at once. In this test stack the
    ...    circuit stays open for 2 seconds; after that one trial call goes through and, as
    ...    Open Library works again, the circuit closes.
    ${query}=    New Work ID
    Search Fails    ${query}
    FOR    ${i}    IN RANGE    5
        ${response}=    GET On Session    api    /book/search    params=q=${query}    expected_status=anything
        Should Be A Problem    ${response}    502
    END
    ${response}=    GET On Session    api    /book/search    params=q=${query}    expected_status=anything
    Should Be A Problem    ${response}    503
    Should Not Be Empty    ${response.headers}[Retry-After]
    ${filter}=    Create Dictionary    method=GET    urlPath=/search.json    queryParameters=${{{"q": {"equalTo": $query}}}}
    ${calls}=    POST On Session    wiremock    /__admin/requests/count    json=${filter}
    Should Be Equal As Integers    ${calls.json()}[count]    5    msg=the open circuit must not call Open Library

    Sleep    2.5s    reason=the circuit stays open for 2 seconds in this stack
    Search Answers    sherlock    1    1
    GET On Session    api    /book/search    params=q=sherlock    expected_status=200

Review Is Accepted When Open Library Is Busy
    [Tags]    resilience
    [Documentation]    When Open Library works but cannot be asked at once (here it answers 429,
    ...    asking the API to slow down), a review of a new book is still accepted with 202, and
    ...    the enricher checks the book when it fetches it. Here the book exists, so the review
    ...    is completed.
    ${work_id}=    New Work ID
    ${work}=    Work    Book
    ${slow_down}=    Reply    429
    ${ok}=    Reply    200    ${work}
    Work Answers    ${work_id}    ${slow_down}    ${ok}
    ${id}=    Create Review    ${work_id}

    ${done}=    Wait Until Review Answers    ${id}    200
    Should Be Equal    ${done.json()}[book][title]    Book
    Open Library Should Have Been Called    /works/${work_id}.json    2

Unchecked Review Of An Unknown Book Fails Later
    [Tags]    resilience
    [Documentation]    A review of a book the API could not check because Open Library was busy
    ...    is accepted with 202. When the enricher finds that Open Library does not know the
    ...    book, the review ends as failed.
    ${work_id}=    New Work ID
    ${slow_down}=    Reply    429
    ${missing}=    Reply    404
    Work Answers    ${work_id}    ${slow_down}    ${missing}
    ${id}=    Create Review    ${work_id}

    ${failed}=    Wait Until Review Answers    ${id}    422
    Should Be Equal    ${failed.json()}[reason]    book not found on Open Library

New Book Is Refused While Open Library Is Failing
    [Tags]    resilience
    [Documentation]    When Open Library fails, the API cannot tell whether a new book exists, so
    ...    the review is refused (here with 502, Open Library returned an error) and nothing is
    ...    saved. Reviews of books already stored are not affected.
    ${work_id}=    New Work ID
    ${error}=    Reply    500
    Work Answers    ${work_id}    ${error}
    ${body}=    Create Dictionary    id=${work_id}    review=x    score=${5}
    ${response}=    Post Review    ${body}
    Should Be A Problem    ${response}    502

Temporary Error Is Retried After A Wait
    [Tags]    resilience
    [Documentation]    When Open Library fails while the enricher fetches the book, the review is not
    ...    failed: the task waits 30 seconds in a wait queue and is tried again. Meanwhile the
    ...    review answers 202; after the retry it is completed. Open Library sees three calls:
    ...    the API check, the failed attempt and the retry.
    ${work_id}=    New Work ID
    ${work}=    Work    Book
    ${ok}=    Reply    200    ${work}
    ${unavailable}=    Reply    503
    Work Answers    ${work_id}    ${ok}    ${unavailable}    ${ok}
    ${id}=    Create Review    ${work_id}

    Sleep    5s    reason=the first attempt has failed by now
    Review Should Answer    ${id}    202
    Wait Until Review Answers    ${id}    200    timeout=60s
    Open Library Should Have Been Called    /works/${work_id}.json    3

Reviews Are Kept While RabbitMQ Is Down
    [Tags]    resilience
    [Documentation]    The transactional outbox at work. With RabbitMQ stopped the API reports itself
    ...    as degraded but still accepts reviews: they are saved with their task in the outbox
    ...    table. When RabbitMQ is back, the tasks are sent and the reviews are completed.
    ${work_id}=    New Work ID
    Book Exists    ${work_id}
    Stop Container    ${RABBITMQ_CONTAINER}
    ${health}=    GET On Session    api    /healthz    expected_status=200
    Should Be Equal    ${health.json()}[status]    degraded
    Should Be Equal    ${health.json()}[checks][rabbitmq]    unavailable

    ${id}=    Create Review    ${work_id}    Written during the outage
    Sleep    2s
    Review Should Answer    ${id}    202

    Start Container And Wait Until Healthy    ${RABBITMQ_CONTAINER}
    Wait Until Review Answers    ${id}    200    timeout=60s
    [Teardown]    Start Container And Wait Until Healthy    ${RABBITMQ_CONTAINER}

Corrupt Message Goes To The Dead-Letter Queue
    [Tags]    resilience
    [Documentation]    A message the enricher cannot read (here, a body that is not JSON) is a bug,
    ...    not a temporary problem: retrying it would never help. The enricher moves it to the
    ...    dead-letter queue, where it can be inspected, and goes on with the other messages.
    ${properties}=    Create Dictionary    type=EnrichReview    delivery_mode=${2}
    ${message}=    Create Dictionary    routing_key=enrich-review    payload={not json
    ...    payload_encoding=string    properties=${properties}
    ${published}=    POST On Session    rabbitmq    /api/exchanges/%2F/book-review/publish    json=${message}
    Should Be True    ${published.json()}[routed]

    ${dead}=    Wait Until Keyword Succeeds    20s    1s    Take One Message    enrich-review.dlq
    Should Be Equal    ${dead}[payload]    {not json

    ${work_id}=    New Work ID
    Book Exists    ${work_id}
    ${id}=    Create Review    ${work_id}    Still working
    Wait Until Review Answers    ${id}    200

# Limits: nginx, in front of the API, limits the requests of each client.

Requests Go Through Nginx
    [Tags]    limits
    [Documentation]    Clients reach the API through nginx, which passes the answers on unchanged.
    ${response}=    GET On Session    nginx    /healthz    expected_status=200
    Should Be Equal    ${response.json()}[status]    ok

Too Many Requests From One Client Are Refused
    [Tags]    limits
    [Documentation]    New reviews and searches may call Open Library, so each client may send only
    ...    a few of them in a row (a burst of ten, then 30 a minute). Beyond that nginx answers
    ...    429 with Retry-After, in the same error format as the API. Here the reviews are
    ...    invalid, so the API rejects them without calling Open Library. Other requests, such
    ...    as reading a review, are still served.
    ${body}=    Create Dictionary    id=not-a-book
    ${statuses}=    Create List
    FOR    ${i}    IN RANGE    15
        ${response}=    POST On Session    nginx    /review    json=${body}    expected_status=anything
        Append To List    ${statuses}    ${response.status_code}
    END
    Should Be Equal As Integers    ${statuses}[0]    422
    Should Be Equal As Integers    ${statuses}[-1]    429
    Should Be A Problem    ${response}    429
    Should Be Equal    ${response.headers}[Retry-After]    1
    GET On Session    nginx    /review/01934b00-0000-7000-8000-000000000099    expected_status=404


*** Keywords ***
Field Should Be Rejected
    [Arguments]    ${field}    ${score}    ${text}    ${message}
    ${body}=    Create Dictionary    id=OL262421W    review=${text}    score=${score}
    ${response}=    Post Review    ${body}
    Should Be A Problem    ${response}    422    ${field}    ${message}

Search Answers
    [Documentation]    Stubs one page of Open Library search results: a work and an edition.
    [Arguments]    ${query}    ${page}    ${total}
    ${work}=    Create Dictionary    key=/works/OL262421W    title=The Adventures of Sherlock Holmes
    ...    author_name=${{["Arthur Conan Doyle"]}}    cover_i=${6717853}    first_publish_year=${1892}
    ${edition}=    Create Dictionary    key=/books/OL7353617M    title=An edition
    ${body}=    Create Dictionary    numFound=${{int($total)}}    docs=${{[$work, $edition]}}
    ${parameters}=    Evaluate    {"q": {"equalTo": $query}, "page": {"equalTo": $page}}
    ${request}=    Create Dictionary    method=GET    urlPath=/search.json    queryParameters=${parameters}
    ${response}=    Create Dictionary    status=${200}    jsonBody=${body}
    ${mapping}=    Create Dictionary    request=${request}    response=${response}
    POST On Session    wiremock    /__admin/mappings    json=${mapping}    expected_status=201

Search Fails
    [Documentation]    Makes every Open Library search for this query answer 500.
    [Arguments]    ${query}
    ${parameters}=    Evaluate    {"q": {"equalTo": $query}}
    ${request}=    Create Dictionary    method=GET    urlPath=/search.json    queryParameters=${parameters}
    ${response}=    Create Dictionary    status=${500}
    ${mapping}=    Create Dictionary    request=${request}    response=${response}
    POST On Session    wiremock    /__admin/mappings    json=${mapping}    expected_status=201

Slow Book
    [Documentation]    A new book that the API checks at once and the enricher gets after 3 seconds.
    ${work_id}=    New Work ID
    ${work}=    Work    Book
    ${check}=    Reply    200    ${work}
    ${slow}=    Reply    200    ${work}    delay=3000
    Work Answers    ${work_id}    ${check}    ${slow}
    RETURN    ${work_id}

Take One Message
    [Documentation]    Removes one message from a queue, through the RabbitMQ management API.
    [Arguments]    ${queue}
    ${request}=    Create Dictionary    count=${1}    ackmode=ack_requeue_false    encoding=auto
    ${response}=    POST On Session    rabbitmq    /api/queues/%2F/${queue}/get    json=${request}
    Length Should Be    ${response.json()}    1
    RETURN    ${response.json()}[0]
