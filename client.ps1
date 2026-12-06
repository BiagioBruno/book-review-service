# A small interactive client for the running service: it shows the actions,
# asks for what each one needs, calls the API and prints the whole answer.
# The same as client.sh, for Windows PowerShell 5.1 and PowerShell 7.
# It needs curl.exe, included in Windows 10 and later. The address can be
# changed with the API_URL environment variable.

$ErrorActionPreference = "Stop"
$ApiUrl = if ($env:API_URL) { $env:API_URL } else { "http://localhost:8080" }
# In Windows PowerShell "curl" is another command, so curl.exe is named in full.
$Curl = if ($env:OS -eq "Windows_NT") { "curl.exe" } else { "curl" }
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$script:LastId = ""

# Calls the API and prints the status, the headers and the body. A body is
# passed in a file, so quotes and accents reach the API unchanged. The ID of a
# new review is kept, so the next actions can use it.
function Invoke-Api([string] $Method, [string] $Path, $Body = $null) {
    $arguments = @("-sS", "-i", "-X", $Method, "$ApiUrl$Path")
    $file = $null
    if ($null -ne $Body) {
        $file = New-TemporaryFile
        [IO.File]::WriteAllText($file.FullName, (ConvertTo-Json $Body -Compress))
        $arguments += @("-H", "Content-Type: application/json", "--data-binary", "@$($file.FullName)")
    }
    try {
        $answer = (& $Curl @arguments) -join "`n"
    } finally {
        if ($file) { Remove-Item $file.FullName }
    }
    Write-Host $answer
    Write-Host ""
    if ($answer -match '"id":"([0-9a-f-]{36})"') { $script:LastId = $Matches[1] }
}

# Asks for a value; Enter alone gives the default shown in brackets.
function Read-Value([string] $Prompt, [string] $Default = "") {
    if ($Default) { $Prompt = "$Prompt [$Default]" }
    $value = Read-Host $Prompt
    if ($value) { return $value }
    return $Default
}

# The score goes as a number; anything else goes as text, and the API rejects it.
function ConvertTo-Score([string] $Value) {
    $number = 0
    if ([int]::TryParse($Value, [ref] $number)) { return $number }
    return $Value
}

function Search-Books {
    $text = Read-Value "Search text"
    $page = Read-Value "Page" "1"
    Invoke-Api GET ("/book/search?q=" + [uri]::EscapeDataString($text) + "&page=" + [uri]::EscapeDataString($page))
}

function New-Review {
    $book = Read-Value "Book ID (from a search, e.g. OL262421W)"
    $score = Read-Value "Score (1-10)"
    $text = Read-Value "Review"
    Invoke-Api POST "/review" ([ordered]@{ id = $book; score = ConvertTo-Score $score; review = $text })
}

function Get-Review {
    $id = Read-Value "Review ID" $script:LastId
    Invoke-Api GET "/review/$id"
}

function Update-Review {
    $id = Read-Value "Review ID" $script:LastId
    $score = Read-Value "New score (1-10)"
    $text = Read-Value "New review"
    Invoke-Api PUT "/review/$id" ([ordered]@{ score = ConvertTo-Score $score; review = $text })
}

function Remove-Review {
    $id = Read-Value "Review ID" $script:LastId
    Invoke-Api DELETE "/review/$id"
}

while ($true) {
    Write-Host @"
Book review service at $ApiUrl

  1) Search books
  2) Create a review
  3) Read a review
  4) Update a review
  5) Delete a review
  6) Check the service health
  q) Quit

"@
    $choice = Read-Host "Choice"
    if ($null -eq $choice) { exit 0 }
    Write-Host ""
    switch ($choice) {
        "1" { Search-Books }
        "2" { New-Review }
        "3" { Get-Review }
        "4" { Update-Review }
        "5" { Remove-Review }
        "6" { Invoke-Api GET "/healthz" }
        "q" { exit 0 }
        default { Write-Host "Unknown choice: $choice" }
    }
}
