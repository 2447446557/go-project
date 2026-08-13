#!/usr/bin/env bash
# @Author: micn
# @Last Modified time: 2024年07月15日 13:20:00

# ./packeage.sh -b 1 编译
# ./packeage.sh -c 标识 -v 0.0.1 版本号默认为 git
# ./packeage.sh -i 1 服务安装
# ./packeage.sh -u 1 服务卸载
# ./packeage.sh -e 1 启动服务
# ./packeage.sh -d 1 停止服务
# ./packeage.sh -a 1 重启服务


VERSION=''
# 外部输入名称
NAME='什锦文化-4G时控器'
# 外部输入Flag
Flag='fAgent-sjwh'
pwd=`pwd`

git_latest_tag() {
    local COMMIT_ID=""
    local TAG_NAME=""
    COMMIT_ID=`git rev-list --tags --max-count=1`
    TAG_NAME=`git describe --tags "${COMMIT_ID}"`

    echo ${TAG_NAME}
}

createJSON(){
  rm -rf ./manifest/version.json
  echo "{
  \"name\":\"${NAME}\",
  \"flag\":\"${Flag}\",
  \"version\":\"${VERSION}\",
  \"time\":\"$(date "+%Y-%m-%d %H:%M:%S")\"
}" >> ./manifest/version.json
}

initVersion(){
   if [[ -z "${VERSION}" ]];then
      VERSION=`git_latest_tag`
   fi
}

# 初始化
init() {
  initVersion
  createJSON
}

# 编译
build() {
  rm -rf ./build
  mkdir build
  go build -o ${Flag}
  cp ${Flag} ./build
  cp -r ./data/  ./build
  cp -r ./manifest/ ./build
  cp ./packeage.sh ./build
}

# 注册服务
install() {
  # 1. 初始化
  rm -rf ./manifest/${Flag}.service
  # 2. 生成 .service
  echo "[Unit]
Description=${Flag} server
After=network.target auditd.service

[Service]
WorkingDirectory=${pwd}
Restart=on-failure
RestartSec=5s
ExecStartPre=/bin/sleep 2
ExecStart=${pwd}/${Flag}

[Install]
WantedBy=multi-user.target" >> ./manifest/${Flag}.service
  # 3. copy 文件
  cp ./manifest/${Flag}.service /etc/systemd/system/
  # 4. 重新加载systemctl
  systemctl daemon-reload
}

# 卸载服务
uninstall(){
  stop
  echo "uninstall ${Flag}.service"
  rm -rf /etc/systemd/system/${Flag}.service
  systemctl daemon-reload
}

# 启动服务
start() {
  echo "start ${Flag}.service"
  systemctl start ${Flag}.service
}

# 停止服务
stop() {
  echo "stop ${Flag}.service"
  systemctl stop ${Flag}.service
}

# 重启服务
restart() {
  echo "restart ${Flag}.service"
  systemctl stop ${Flag}.service
}

while getopts "c:v:a:i:e:d:u:b" OPT;
do
    case ${OPT} in
    c) Flag=${OPTARG}
    ;;
    v) VERSION=${OPTARG}
    ;;
    a) restart
    ;;
    i) install
    ;;
    e) start
    ;;
    d) stop
    ;;
    u) uninstall
    ;;
    b) build
    ;;
    esac
done

init