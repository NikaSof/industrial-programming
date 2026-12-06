$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
try {
    # Версия зафиксирована; глобальная установка swag и изменение PATH не нужны.
    go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go -o docs --parseInternal
    if ($LASTEXITCODE -ne 0) { throw 'Swagger generation failed' }
} finally {
    Pop-Location
}
