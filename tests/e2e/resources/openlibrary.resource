*** Settings ***
Documentation       The fake Open Library: WireMock stubs created through its admin API.
...                 A stub can give different replies to consecutive calls: the first call
...                 usually comes from the API checking the book, the second from the enricher.
Resource            common.resource


*** Keywords ***
New Work ID
    [Documentation]    A work ID no other test uses, so no test sees a book cached by another.
    ${id}=    Evaluate    "OL%dW" % (time.time_ns() // 1000 % 10**15)    modules=time
    RETURN    ${id}

Work
    [Documentation]    The body of an Open Library work, shaped like the real one.
    [Arguments]    ${title}    @{author_ids}
    ${authors}=    Evaluate    [{"author": {"key": "/authors/" + a}} for a in $author_ids]
    ${work}=    Create Dictionary
    ...    type=${{{"key": "/type/work"}}}
    ...    title=${title}
    ...    subjects=${{["Detective", "Fiction"]}}
    ...    description=${{{"type": "/type/text", "value": "Twelve stories."}}}
    ...    covers=${{[-1, 6717853]}}
    ...    authors=${authors}
    RETURN    ${work}

Reply
    [Documentation]    One reply of the fake Open Library: a status, a body and an optional delay.
    [Arguments]    ${status}=200    ${body}=${None}    ${delay}=0
    IF    $body is None
        ${body}=    Create Dictionary    error=notfound
    END
    ${reply}=    Create Dictionary    status=${{int($status)}}    jsonBody=${body}    fixedDelayMilliseconds=${{int($delay)}}
    RETURN    ${reply}

Open Library Answers
    [Documentation]    Makes the URL give the replies in order, one per call; the last one repeats.
    [Arguments]    ${url}    @{replies}
    ${last}=    Evaluate    len($replies) - 1
    FOR    ${i}    ${reply}    IN ENUMERATE    @{replies}
        ${request}=    Create Dictionary    method=GET    url=${url}
        ${mapping}=    Create Dictionary    request=${request}    response=${reply}
        ...    scenarioName=${url}    requiredScenarioState=${{"Started" if $i == 0 else f"call {$i + 1}"}}
        IF    ${i} < ${last}
            Set To Dictionary    ${mapping}    newScenarioState=call ${{$i + 2}}
        END
        POST On Session    wiremock    /__admin/mappings    json=${mapping}    expected_status=201
    END

Work Answers
    [Documentation]    Stubs /works/{id}.json with the given replies.
    [Arguments]    ${work_id}    @{replies}
    Open Library Answers    /works/${work_id}.json    @{replies}

Author Exists
    [Arguments]    ${author_id}    ${name}    ${birth_date}
    ${body}=    Create Dictionary    name=${name}    birth_date=${birth_date}
    ${reply}=    Reply    200    ${body}
    Open Library Answers    /authors/${author_id}.json    ${reply}

Book Exists
    [Documentation]    A work that Open Library always finds, with no authors.
    [Arguments]    ${work_id}    ${title}=Book
    ${body}=    Work    ${title}
    ${reply}=    Reply    200    ${body}
    Work Answers    ${work_id}    ${reply}

Calls To Open Library
    [Documentation]    How many requests the fake Open Library received for a URL.
    [Arguments]    ${url}
    ${filter}=    Create Dictionary    method=GET    url=${url}
    ${response}=    POST On Session    wiremock    /__admin/requests/count    json=${filter}
    RETURN    ${response.json()}[count]

Open Library Should Have Been Called
    [Arguments]    ${url}    ${times}
    ${calls}=    Calls To Open Library    ${url}
    Should Be Equal As Integers    ${calls}    ${times}    msg=${url} was called ${calls} times, expected ${times}
