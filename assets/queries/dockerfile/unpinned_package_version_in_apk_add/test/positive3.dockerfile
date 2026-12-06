FROM alpine:3.24.4
RUN apk add --no-cache curl && echo done;
RUN apk add --no-cache curl; echo done
RUN apk add --no-cache curl || echo failed
RUN apk add --no-cache curl | tee /tmp/apk.log
RUN apk add --no-cache curl \
 && case "$(uname -m)" in \
    x86_64) echo x64 ;; \
    esac
