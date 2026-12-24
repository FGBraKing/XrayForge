#!/bin/sh
# 仅供 cmd/xrayforge CLI 测试：根据环境变量模拟原生校验未完成分支。
if [ "$1" = "version" ]; then
  echo "Xray 26.12.22 (test fake)"
  exit 0
fi
case "$(basename "$0")" in
  *timeout)
    sleep 5
    ;;
  *unknown)
    echo "unrecognized native result"
    exit 42
    ;;
  *rejected)
    echo "Xray 26.12.22"
    echo "Failed to start: synthetic rejection"
    exit 23
    ;;
  *)
    echo "Xray 26.12.22"
    echo "Configuration OK."
    exit 0
    ;;
esac
