FROM python:3.12-slim AS base
RUN useradd -u 10001 app
USER app

FROM python:3.13-slim AS base
RUN pip install Flask==0.11.1

FROM base AS final
WORKDIR /home/app
CMD ["python","-V"]
