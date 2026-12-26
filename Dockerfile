FROM debian:bookworm-slim

ARG TARGETPLATFORM

RUN apt-get update && apt-get install -y --no-install-recommends \
    wget \
    gnupg \
    curl \
    ca-certificates && \
    curl -fsSL https://www.mongodb.org/static/pgp/server-8.0.asc | gpg --dearmor -o /usr/share/keyrings/mongodb-server-8.0.gpg && \
    echo "deb [ signed-by=/usr/share/keyrings/mongodb-server-8.0.gpg ] http://repo.mongodb.org/apt/debian bookworm/mongodb-org/8.0 main" > /etc/apt/sources.list.d/mongodb-org-8.0.list && \
    apt-get update && apt-get install -y --no-install-recommends mongodb-database-tools && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

COPY $TARGETPLATFORM/mongo-backup /usr/local/bin/mongo-backup
RUN chmod +x /usr/local/bin/mongo-backup

WORKDIR /tmp/backup

ENTRYPOINT ["/usr/local/bin/mongo-backup"]
