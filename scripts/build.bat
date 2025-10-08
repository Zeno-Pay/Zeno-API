@REM Remove existing binary if it exists
if exist zeno.exe del zeno.exe

@REM Build the Go application
go build -o zeno.exe cmd/server/main.go