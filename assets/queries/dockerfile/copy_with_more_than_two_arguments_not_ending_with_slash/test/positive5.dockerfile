FROM alpine:3.19
ARG ARG_DEST_1=/app
ARG ARG_DEST_2=/app
COPY main.py lib.py $ARG_DEST_1
COPY main.py lib.py ${ARG_DEST_2}
ENV ENV_DEST_1=/srv
ENV ENV_DEST_2=/srv
COPY main.py lib.py $ENV_DEST_1
COPY main.py lib.py ${ENV_DEST_2}
COPY main.py lib.py /opt
COPY main.py lib.py /opt
ENV ENV_DEST_3=/opt
COPY main.py lib.py $ENV_DEST_3
