FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0

RUN apt-get update && \
    apt-get install --no-install-recommends -y \
        clamav-freshclam \
        ca-certificates \
        gettext-base && rm -rf /var/lib/apt/lists/*
RUN ln -s /dev/stdout /var/log/clamav/clamav.log

COPY conf.d/freshclam.conf.template /etc/clamav/freshclam.conf.template
COPY src/run.sh /usr/local/bin/run.sh
RUN chmod +x /usr/local/bin/run.sh && \
    chmod 644 /etc/clamav/freshclam.conf && \
    chown clamav:clamav /var/lib/clamav

USER clamav
# clamd と共有する volume。ECS は空 volume 作成時に VOLUME 宣言パスの所有権を
# 引き継ぐため、clamav パッケージが両イメージで同一 uid/gid(trixie では 996:996) を割り当てる
# ことで起動順によらず所有権が揃う
VOLUME ["/var/lib/clamav"]
# read-only root filesystem 対応: 設定生成と freshclam 実行は run.sh 内で行う
CMD ["run.sh"]
