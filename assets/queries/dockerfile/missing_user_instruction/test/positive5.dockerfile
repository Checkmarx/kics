FROM python:3.12-slim AS base
RUN pip install Flask==0.11.1

FROM base AS test
RUN useradd -u 10001 app
USER app

FROM base AS final
WORKDIR /home/app
CMD ["python","-V"]
