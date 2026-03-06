FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    chromium ca-certificates && \
    rm -rf /var/lib/apt/lists/*
ENV CHROME_PATH=/usr/bin/chromium
WORKDIR /opt/receipt
COPY receipt-linux-amd64 ./receipt
RUN chmod +x ./receipt
EXPOSE 8080
ENTRYPOINT ["./receipt", "-db", "/data/receipt.db"]
