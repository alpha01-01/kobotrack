$files = Get-ChildItem -Path 'C:\Final' -Recurse -Filter *.md
foreach ($f in $files) {
    $path = $f.FullName
    $content = Get-Content -Path $path -Raw
    if ($content -notmatch '\*\*Last updated:') {
        Add-Content -Path $path -Value "`n`n**Last updated: 2026-02-07**"
    } else {
        (Get-Content -Path $path) -replace '(?m)\*\*Last updated:.*\*\*','**Last updated: 2026-02-07**' | Set-Content -Path $path
    }
}
Get-ChildItem -Path 'C:\Final' -Recurse -Filter *.md | Select-Object -ExpandProperty FullName
