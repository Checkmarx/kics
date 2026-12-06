FROM alpine:3.24.4
RUN apk add --no-cache curl=8.23.0-r0 ca-certificates=20261020-r0 && echo done;
RUN apk add --no-cache curl=8.23.0-r0; echo done
RUN apk add --no-cache curl=8.23.0-r0 || echo failed
RUN apk add --no-cache curl=8.23.0-r0 | tee /tmp/apk.log
RUN apk add --no-cache curl=8.23.0-r0 && echo done
RUN apk add --no-cache curl=8.23.0-r0 ca-certificates=20261020-r0 \
 && case "$(uname -m)" in \
    x86_64) echo x64 ;; \
    aarch64) echo arm64 ;; \
    esac
