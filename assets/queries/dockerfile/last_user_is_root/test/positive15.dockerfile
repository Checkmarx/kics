FROM python:3.12-slim AS base
RUN useradd -u 10001 app
USER app

FROM base AS deps
USER root
RUN pip install Flask==0.11.1

FROM deps AS final
WORKDIR /home/app
CMD ["python","-V"]
