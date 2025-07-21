@echo off
chcp 65001 >nul
title DNSPod DDNS 环境变量配置

echo.
echo ========================================
echo   DNSPod DDNS 环境变量快速配置脚本
echo ========================================
echo.

REM 检查管理员权限
net session >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 此脚本需要管理员权限运行
    echo 请右键点击此文件，选择"以管理员身份运行"
    echo.
    pause
    exit /b 1
)

echo [信息] 检测到管理员权限，开始配置环境变量...
echo.

REM 设置必需的环境变量
echo ----------------------------------------
echo 配置必需的环境变量
echo ----------------------------------------
echo.

:input_secret_id
set /p SECRET_ID="请输入腾讯云 SecretId: "
if "%SECRET_ID%"=="" (
    echo [错误] SecretId 不能为空，请重新输入
    goto input_secret_id
)

:input_secret_key
set /p SECRET_KEY="请输入腾讯云 SecretKey: "
if "%SECRET_KEY%"=="" (
    echo [错误] SecretKey 不能为空，请重新输入
    goto input_secret_key
)

:input_domain
set /p DOMAIN="请输入要更新的域名 (如: example.com): "
if "%DOMAIN%"=="" (
    echo [错误] 域名不能为空，请重新输入
    goto input_domain
)

echo.
echo ----------------------------------------
echo 配置可选的环境变量
echo ----------------------------------------
echo.

set /p SUBDOMAIN="请输入主机记录 (默认: align，直接回车使用默认): "
if "%SUBDOMAIN%"=="" set SUBDOMAIN=align

set /p RECORD_LINE="请输入记录线路 (默认: 默认，直接回车使用默认): "
if "%RECORD_LINE%"=="" set RECORD_LINE=默认

set /p TTL="请输入TTL值 (默认: 600，直接回车使用默认): "
if "%TTL%"=="" set TTL=600

echo.
echo ----------------------------------------
echo 确认配置信息
echo ----------------------------------------
echo.
echo 腾讯云 SecretId: %SECRET_ID%
echo 腾讯云 SecretKey: %SECRET_KEY:~0,8%********
echo 域名: %DOMAIN%
echo 主机记录: %SUBDOMAIN%
echo 记录线路: %RECORD_LINE%
echo TTL: %TTL%
echo.

:confirm
set /p CONFIRM="确认设置这些环境变量吗？(Y/N): "
if /i "%CONFIRM%"=="Y" goto set_env
if /i "%CONFIRM%"=="N" goto cancel
echo 请输入 Y 或 N
goto confirm

:set_env
echo.
echo [信息] 正在设置环境变量...

REM 设置系统环境变量
setx TENCENTCLOUD_SECRET_ID "%SECRET_ID%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 TENCENTCLOUD_SECRET_ID 失败
    goto error_exit
)
echo [成功] TENCENTCLOUD_SECRET_ID 设置完成

setx TENCENTCLOUD_SECRET_KEY "%SECRET_KEY%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 TENCENTCLOUD_SECRET_KEY 失败
    goto error_exit
)
echo [成功] TENCENTCLOUD_SECRET_KEY 设置完成

setx DOMAIN "%DOMAIN%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 DOMAIN 失败
    goto error_exit
)
echo [成功] DOMAIN 设置完成

setx SUBDOMAIN "%SUBDOMAIN%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 SUBDOMAIN 失败
    goto error_exit
)
echo [成功] SUBDOMAIN 设置完成

setx RECORD_LINE "%RECORD_LINE%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 RECORD_LINE 失败
    goto error_exit
)
echo [成功] RECORD_LINE 设置完成

setx TTL "%TTL%" /M >nul 2>&1
if %errorLevel% neq 0 (
    echo [错误] 设置 TTL 失败
    goto error_exit
)
echo [成功] TTL 设置完成

echo.
echo ========================================
echo         环境变量配置完成！
echo ========================================
echo.
echo [重要] 环境变量已设置完成，但需要重启服务或程序才能生效
echo.
echo 下一步操作：
echo 1. 测试配置: ddns.exe
echo 2. 安装服务: ddns.exe install
echo 3. 启动服务: ddns.exe start
echo.
goto success_exit

:cancel
echo.
echo [信息] 用户取消操作，未设置任何环境变量
goto normal_exit

:error_exit
echo.
echo [错误] 环境变量设置过程中出现错误
echo 请检查是否有足够的权限，或手动设置环境变量
echo.
pause
exit /b 1

:success_exit
echo 按任意键退出...
pause >nul
exit /b 0

:normal_exit
echo.
pause
exit /b 0 