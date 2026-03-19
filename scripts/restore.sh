#!/bin/bash

# MongoDB恢复脚本

# 配置参数
MONGODB_HOST="localhost"
MONGODB_PORT="27017"
MONGODB_USER=""
MONGODB_PASSWORD=""
DATABASE="token-bank"
BACKUP_FILE=""

# 检查参数
if [ -z "${BACKUP_FILE}" ]; then
    echo "Usage: $0 <backup_file>"
    exit 1
fi

# 检查备份文件是否存在
if [ ! -f "${BACKUP_FILE}" ]; then
    echo "Backup file not found: ${BACKUP_FILE}"
    exit 1
fi

# 执行恢复
if [ -z "${MONGODB_USER}" ] || [ -z "${MONGODB_PASSWORD}" ]; then
    mongorestore --host ${MONGODB_HOST} --port ${MONGODB_PORT} --db ${DATABASE} --gzip --archive=${BACKUP_FILE}
else
    mongorestore --host ${MONGODB_HOST} --port ${MONGODB_PORT} --username ${MONGODB_USER} --password ${MONGODB_PASSWORD} --db ${DATABASE} --gzip --archive=${BACKUP_FILE}
fi

# 检查恢复是否成功
if [ $? -eq 0 ]; then
    echo "Restore completed successfully from: ${BACKUP_FILE}"
else
    echo "Restore failed"
    exit 1
fi