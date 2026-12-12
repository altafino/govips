# Reproducible build and test image: Go 1.27.5 and libvips 8.19.0.
# Distro libraries are the codec dependencies. libvips itself is built
# from the upstream tarball into /opt so the image does not depend on
# Ubuntu's older libvips package.
FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    GOTOOLCHAIN=local \
    PATH=/usr/local/go/bin:${PATH} \
    PKG_CONFIG_PATH=/opt/vips-8.19/lib/x86_64-linux-gnu/pkgconfig \
    LD_LIBRARY_PATH=/opt/vips-8.19/lib/x86_64-linux-gnu

RUN apt-get update && apt-get install -y --no-install-recommends \
        build-essential ca-certificates curl g++ gcc git meson ninja-build \
        pkg-config python3 \
        libarchive-dev libaom-dev libcairo2-dev libcfitsio-dev libcgif-dev \
        libde265-dev libexif-dev libfftw3-dev libfontconfig1-dev libfreetype-dev \
        libglib2.0-dev libheif-dev libimagequant-dev libjpeg-turbo8-dev \
        libjxl-dev liblcms2-dev libomp-dev libopenexr-dev libopenjp2-7-dev \
        libpango1.0-dev libpng-dev libpoppler-glib-dev librsvg2-dev \
        libspng-dev libtiff-dev libwebp-dev \
        libheif-plugin-aomenc libheif-plugin-dav1d libheif-plugin-libde265 \
        libheif-plugin-x265 \
    && rm -rf /var/lib/apt/lists/*

ARG GO_VERSION=1.27.5
ARG GO_SHA256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
RUN curl -fsSL -o /tmp/go.tgz "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
    && echo "${GO_SHA256}  /tmp/go.tgz" | sha256sum -c - \
    && tar -C /usr/local -xzf /tmp/go.tgz \
    && rm /tmp/go.tgz

COPY scripts/install-libvips.sh /tmp/install-libvips.sh
RUN PREFIX=/opt/vips-8.19 bash /tmp/install-libvips.sh 8.19.0 && rm /tmp/install-libvips.sh

WORKDIR /src
COPY . .
RUN go mod download && go build ./...

CMD ["make", "test"]
