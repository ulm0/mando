# u-boot-rockchip.bin for the Radxa ZERO 3W: mainline U-Boot + mainline TF-A (BL31). The only Rockchip binary is the DDR init (TPL), from rkbin.
# Output: /u-boot-rockchip.bin, written raw at sector 64 (32 KiB) of the eMMC by scripts/mkimg.sh.
# Built natively on an arm64 builder (the same arm64 docker daemon LinuxKit needs): no cross compiler.
# Secure boot (signed FIT + the key hash in OTP) is NOT turned on here: docs/secure-boot.md. Never fuse a board before the image boots end to end.
FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS build
RUN apk add --no-cache git make gcc musl-dev bison flex bc dtc linux-headers \
    python3 python3-dev py3-setuptools py3-elftools swig openssl-dev gnutls-dev util-linux-dev
# U-Boot v2026.10
ARG UBOOT_REF=5508406582f6f7120dce0c4b3059819a41788db2
# TF-A v2.16.0 (has plat/rockchip/rk3568, which covers the RK3566)
ARG TFA_REF=87cc230066271910096e025cf07376dba6c361d8
# rkbin, 2026-06-26: the DDR blob named in RKBOOT/RK3566MINIALL.ini at that commit
ARG RKBIN_REF=3e288fe814e059dd06833495f845cab04ac20a5c
ARG DDR_BLOB=bin/rk35/rk3566_ddr_1056MHz_v1.26.bin
WORKDIR /w
RUN git init -q tfa && git -C tfa fetch -q --depth 1 https://github.com/ARM-software/arm-trusted-firmware "$TFA_REF" && git -C tfa checkout -q FETCH_HEAD && \
    git init -q uboot && git -C uboot fetch -q --depth 1 https://github.com/u-boot/u-boot "$UBOOT_REF" && git -C uboot checkout -q FETCH_HEAD && \
    git init -q rkbin && git -C rkbin fetch -q --depth 1 --filter=blob:none https://github.com/rockchip-linux/rkbin "$RKBIN_REF" && \
    git -C rkbin checkout -q FETCH_HEAD -- "$DDR_BLOB"
RUN make -C tfa -j"$(nproc)" PLAT=rk3568 bl31
RUN cd uboot && make radxa-zero-3-rk3566_defconfig && \
    make -j"$(nproc)" BL31=/w/tfa/build/rk3568/release/bl31/bl31.elf ROCKCHIP_TPL=/w/rkbin/"$DDR_BLOB" && \
    mkdir -p /out && cp u-boot-rockchip.bin /out/ && sha256sum /out/u-boot-rockchip.bin
FROM scratch
COPY --from=build /out/ /
