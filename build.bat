@echo off
setlocal

set APP_NAME=MihonGo
set MAIN_PACKAGE=./cmd/mihongo
set CGO_ENABLED=1
set PATH=C:\msys64\mingw64\bin;%PATH%

echo Building %APP_NAME% for Windows...
go build -ldflags -H=windowsgui -tags "desktop,windows" -o "%APP_NAME%.exe" "%MAIN_PACKAGE%"

if %ERRORLEVEL% EQU 0 (
    echo %APP_NAME% has been successfully built.
) else (
    echo Build failed.
    exit /b 1
)

echo Build process completed.