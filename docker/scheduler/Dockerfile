# Ofeliaの公式イメージをベースにする
FROM mcuadros/ofelia:0.3.22

# Ofeliaコンテナ内でdockerコマンドを使えるようにインストールする
# OfeliaはAlpine Linuxベースなのでapkコマンドを使用
RUN apk add --no-cache docker-cli

CMD ["daemon", "--docker"]