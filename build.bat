@echo off
setlocal

set APP_NAME=MihonGo
set MAIN_PACKAGE=./cmd/mihongo
set CGO_ENABLED=1
set PATH=C:\msys64\mingw64\bin;%PATH%

echo Building %APP_NAME% for Windows...

echo Building GUI version (no console window)...
go build -ldflags -H=windowsgui -tags "desktop,windows" -o "%APP_NAME%.exe" "%MAIN_PACKAGE%"

if %ERRORLEVEL% EQU 0 (
    echo GUI version built successfully.
) else (
    echo GUI build failed.
    exit /b 1
)

echo Building console version (with console window for debugging)...
go build -tags "desktop,windows" -o "%APP_NAME%_console.exe" "%MAIN_PACKAGE%"

if %ERRORLEVEL% EQU 0 (
    echo Console version built successfully.
    echo.
    echo Build completed successfully!
    echo - %APP_NAME%.exe (GUI version - no console window)
    echo - %APP_NAME%_console.exe (Console version - for debugging)
    echo.
    echo Note: Log files are created in the 'logs' directory.
    echo Use the console version to see log output in the terminal.
) else (
    echo Console build failed.
    exit /b 1
)

echo Build process completed.