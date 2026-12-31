FROM python:3.12-slim AS base
RUN useradd -u 10001 app
USER app
HEALTHCHECK CMD ["true"]

FROM base AS final
WORKDIR /home/app
CMD ["python","-V"]
