@echo off

:: MongoDB恢复脚本（Windows）

:: 配置参数
set MONGODB_HOST=localhost
set MONGODB_PORT=27017
set MONGODB_USER=
set MONGODB_PASSWORD=
set DATABASE=token-bank
set BACKUP_FILE=%1

:: 检查参数
if "%BACKUP_FILE%"=="" (
    echo Usage: %0 ^<backup_file^
    exit /b 1
)

:: 检查备份文件是否存在
if not exist "%BACKUP_FILE%" (
    echo Backup file not found: %BACKUP_FILE%
    exit /b 1
)

:: 执行恢复
if "%MONGODB_USER%"=="" ( 
    mongorestore --host %MONGODB_HOST% --port %MONGODB_PORT% --db %DATABASE% --gzip --archive="%BACKUP_FILE%"
) else (
    mongorestore --host %MONGODB_HOST% --port %MONGODB_PORT% --username %MONGODB_USER% --password %MONGODB_PASSWORD% --db %DATABASE% --gzip --archive="%BACKUP_FILE%"
)

:: 检查恢复是否成功
if %errorlevel% equ 0 (
    echo Restore completed successfully from: %BACKUP_FILE%
) else (
    echo Restore failed
    exit /b 1
)