FROM python:3.12-slim AS base
USER root
RUN pip install Flask==0.11.1

FROM base AS final
WORKDIR /home/app
CMD ["python","-V"]
