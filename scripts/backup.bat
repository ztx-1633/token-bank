@echo off

:: MongoDB备份脚本（Windows）

:: 配置参数
set MONGODB_HOST=localhost
set MONGODB_PORT=27017
set MONGODB_USER=
set MONGODB_PASSWORD=
set DATABASE=token-bank
set BACKUP_DIR=D:\backup\mongodb
set DATE=%date:~0,4%%date:~5,2%%date:~8,2%_%time:~0,2%%time:~3,2%%time:~6,2%
set BACKUP_FILE=%BACKUP_DIR%\%DATABASE%_%DATE%.gz

:: 创建备份目录
mkdir "%BACKUP_DIR%" 2>nul

:: 执行备份
if "%MONGODB_USER%"=="" ( 
    mongodump --host %MONGODB_HOST% --port %MONGODB_PORT% --db %DATABASE% --gzip --archive="%BACKUP_FILE%"
) else (
    mongodump --host %MONGODB_HOST% --port %MONGODB_PORT% --username %MONGODB_USER% --password %MONGODB_PASSWORD% --db %DATABASE% --gzip --archive="%BACKUP_FILE%"
)

:: 检查备份是否成功
if %errorlevel% equ 0 (
    echo Backup completed successfully: %BACKUP_FILE%
    
    :: 清理7天前的备份
    forfiles /p "%BACKUP_DIR%" /m %DATABASE%_*.gz /d -7 /c "cmd /c del @file"
) else (
    echo Backup failed
    exit /b 1
)