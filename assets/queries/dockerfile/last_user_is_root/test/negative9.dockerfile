FROM python:3.12-slim AS base
RUN useradd -u 10001 app
USER root

FROM base AS final
WORKDIR /home/app
USER app
CMD ["python","-V"]
