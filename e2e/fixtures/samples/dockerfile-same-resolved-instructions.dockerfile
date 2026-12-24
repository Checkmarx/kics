FROM alpine:3.19
ARG ARG_DIR_1=src
ARG ARG_DIR_2=src
RUN cd $ARG_DIR_1
RUN cd ${ARG_DIR_2}

FROM alpine:3.18
ENV ENV_DIR_1=lib
ENV ENV_DIR_2=lib
RUN cd $ENV_DIR_1
RUN cd ${ENV_DIR_2}

FROM alpine:3.17
ENV ENV_DIR=bin
RUN cd bin
RUN cd $ENV_DIR
RUN cd bin
