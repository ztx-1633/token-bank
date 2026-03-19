#!/bin/bash

# MongoDB备份脚本

# 配置参数
MONGODB_HOST="localhost"
MONGODB_PORT="27017"
MONGODB_USER=""
MONGODB_PASSWORD=""
DATABASE="token-bank"
BACKUP_DIR="/backup/mongodb"
DATE=$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="${BACKUP_DIR}/${DATABASE}_${DATE}.gz"

# 创建备份目录
mkdir -p ${BACKUP_DIR}

# 执行备份
if [ -z "${MONGODB_USER}" ] || [ -z "${MONGODB_PASSWORD}" ]; then
    mongodump --host ${MONGODB_HOST} --port ${MONGODB_PORT} --db ${DATABASE} --gzip --archive=${BACKUP_FILE}
else
    mongodump --host ${MONGODB_HOST} --port ${MONGODB_PORT} --username ${MONGODB_USER} --password ${MONGODB_PASSWORD} --db ${DATABASE} --gzip --archive=${BACKUP_FILE}
fi

# 检查备份是否成功
if [ $? -eq 0 ]; then
    echo "Backup completed successfully: ${BACKUP_FILE}"
    
    # 清理7天前的备份
    find ${BACKUP_DIR} -name "${DATABASE}_*.gz" -mtime +7 -delete
else
    echo "Backup failed"
    exit 1
fi