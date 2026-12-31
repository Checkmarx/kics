ARG PARENT=deps

FROM python:3.12-slim AS Base
RUN useradd -u 10001 app
USER app

FROM base AS deps
COPY requirements.txt ./

FROM ${PARENT}
WORKDIR /home/app
CMD ["python","-V"]
