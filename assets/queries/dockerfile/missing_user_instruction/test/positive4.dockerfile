FROM python:3.12-slim AS base
RUN useradd -u 10001 app
USER app

FROM python:3.12-slim AS final
COPY --from=base /home/app /home/app
CMD ["python","-V"]
