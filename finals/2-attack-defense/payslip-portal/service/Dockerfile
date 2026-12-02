FROM golang:1.23-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /payslip ./cmd/payslip

FROM debian:bookworm-slim
ARG APP_UID=65532
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        fonts-dejavu-core \
        tini \
        wkhtmltopdf \
        xvfb \
        xauth \
    && rm -rf /var/lib/apt/lists/* \
    && install -d -m 0700 -o ${APP_UID} -g ${APP_UID} /tmp/runtime-${APP_UID} \
    && install -d -m 0750 -o root -g ${APP_UID} /etc/payslip \
    && printf '%032d\n' 1 > /etc/payslip/flag1 \
    && printf '%032d\n' 2 > /etc/payslip/flag2 \
    && chown root:${APP_UID} /etc/payslip/flag1 /etc/payslip/flag2 \
    && chmod 0640 /etc/payslip/flag1 /etc/payslip/flag2 \
    && install -d -m 0755 /app/rules
WORKDIR /app
COPY --chown=${APP_UID}:${APP_UID} rules/current.go /app/rules/current.go
COPY --from=build /payslip /app/payslip
ENV HOME=/tmp XDG_CACHE_HOME=/tmp/.cache XDG_RUNTIME_DIR=/tmp/runtime-${APP_UID}
USER ${APP_UID}:${APP_UID}
EXPOSE 8888
ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["xvfb-run", "-a", "/app/payslip"]
