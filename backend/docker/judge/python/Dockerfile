FROM python:3.11-slim-bookworm

ARG IMAGE_VERSION=1.0.0
LABEL org.opencontainers.image.title="codearena-judge-python" \
      org.opencontainers.image.version="${IMAGE_VERSION}" \
      com.codearena.language="python" \
      com.codearena.judge-version="${IMAGE_VERSION}"

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

RUN apt-get update && apt-get install -y --no-install-recommends \
        time \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd -g 65532 judge \
    && useradd -u 65532 -g 65532 -d /tmp -s /usr/sbin/nologin judge \
    && mkdir -p /work \
    && chown 65532:65532 /work

COPY measure.sh /usr/local/bin/measure
RUN sed -i 's/\r$//' /usr/local/bin/measure && chmod 0755 /usr/local/bin/measure

WORKDIR /work
USER 65532:65532
