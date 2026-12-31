FROM python:3.12-slim AS base
USER root
RUN useradd -u 10001 app

FROM base AS deps
USER app

FROM deps AS final
WORKDIR /home/app
CMD ["python","-V"]
