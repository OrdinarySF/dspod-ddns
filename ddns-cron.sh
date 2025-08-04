#!/bin/sh

# DNSPod DDNS 定时执行脚本 (crontab版本)
# 添加到crontab: */5 * * * * /root/ddns-cron.sh

# 环境变量
export TENCENTCLOUD_SECRET_ID="your_secret_id"
export TENCENTCLOUD_SECRET_KEY="your_secret_key"
export DOMAIN="example.com"
export SUBDOMAIN="@"
export RECORD_LINE="默认"
export TTL="600"

# 执行DDNS更新
/root/dnspod-ddns >> /var/log/dnspod-ddns.log 2>&1