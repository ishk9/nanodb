#!/bin/bash

# NanoDB Database Initialization Script

set -e

# Configuration
DATA_DIR="./data"
LOG_DIR="./logs"
CONFIG_FILE="./config/nanodb.conf"

echo "Initializing NanoDB..."

# Create necessary directories
echo "Creating directories..."
mkdir -p "$DATA_DIR"
mkdir -p "$LOG_DIR"
mkdir -p "./config"

# Create default configuration file
echo "Creating default configuration..."
cat > "$CONFIG_FILE" << EOF
# NanoDB Configuration File

[server]
host = localhost
port = 3306
data_dir = ./data
log_level = info

[storage]
page_size = 4096
buffer_pool_size = 100
max_file_size = 1073741824  # 1GB

[network]
max_connections = 1000
connection_timeout = 30
read_timeout = 30
write_timeout = 30

[logging]
log_file = ./logs/nanodb.log
max_log_size = 100MB
max_log_files = 5
EOF

echo "Configuration created at $CONFIG_FILE"

# Set permissions
chmod 755 "$DATA_DIR"
chmod 755 "$LOG_DIR"
chmod 644 "$CONFIG_FILE"

echo "NanoDB initialization complete!"
echo "Data directory: $DATA_DIR"
echo "Log directory: $LOG_DIR"
echo "Config file: $CONFIG_FILE"
