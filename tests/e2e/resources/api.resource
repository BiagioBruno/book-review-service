*** Settings ***
Documentation       Keywords that use book-review-api as a client would.
Resource            common.resource
Library             Collections


*** Keywords ***
Create Review
    [Documentation]    Posts a review that must be accepted, and returns its ID.
    [Arguments]    ${work_id}    ${text}=A good book    ${score}=8
    ${body}=    Create Dictionary    id=${work_id}    review=${text}    score=${{int($score)}}
    ${response}=    POST On Session    api    /review    json=${body}    expected_status=202
    RETURN    ${response.json()}[id]

Post Review
    [Documentation]    Posts any body and returns the response, whatever its status.
    [Arguments]    ${body}
    ${response}=    POST On Session    api    /review    json=${body}    expected_status=anything
    RETURN    ${response}

Get Review
    [Arguments]    ${id}
    ${response}=    GET On Session    api    /review/${id}    expected_status=anything
    RETURN    ${response}

Review Should Answer
    [Arguments]    ${id}    ${status}
    ${response}=    Get Review    ${id}
    Should Be Equal As Integers    ${response.status_code}    ${status}    msg=GET /review/${id}: ${response.text}
    RETURN    ${response}

Wait Until Review Answers
    [Documentation]    Polls the review, as a client would, until it answers with the given status.
    [Arguments]    ${id}    ${status}    ${timeout}=20s
    ${response}=    Wait Until Keyword Succeeds    ${timeout}    500ms    Review Should Answer    ${id}    ${status}
    RETURN    ${response}

Should Be A Problem
    [Documentation]    Checks an RFC 9457 error response, and the field it blames when given.
    [Arguments]    ${response}    ${status}    ${field}=${None}    ${message}=${None}
    Should Be Equal As Integers    ${response.status_code}    ${status}    msg=${response.text}
    Should Be Equal    ${response.headers}[Content-Type]    application/problem+json
    Should Be Equal As Integers    ${response.json()}[status]    ${status}
    IF    $field is not None
        ${error}=    Set Variable    ${response.json()}[errors][0]
        Should Be Equal    ${error}[field]    ${field}
        IF    $message is not None    Should Be Equal    ${error}[message]    ${message}
    END
