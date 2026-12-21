FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS root
# iproute2 for `ip link ... type can`: busybox's ip has no CAN support. Pin the apk version once it is checked against the 3.24 index.
RUN mkdir -p /out/etc/apk && cp -r /etc/apk/* /out/etc/apk/ && \
    apk add --no-cache --initdb -p /out alpine-baselayout-data busybox musl iproute2 && \
    rm -rf /out/etc/apk /out/lib/apk /out/var/cache /out/usr/share/man /out/usr/share/doc
FROM scratch
COPY --from=root /out/ /
COPY can-up.sh /usr/local/bin/can-up.sh
