FROM ubuntu:22.04
ARG ARG_PKG_1=curl
ARG ARG_PKG_2=curl
RUN apt-get update
RUN apt-get install -y $ARG_PKG_1
RUN apt-get install -y ${ARG_PKG_2}

FROM ubuntu:20.04
ENV ENV_PKG_1=wget
ENV ENV_PKG_2=wget
RUN apt-get update
RUN apt-get install -y $ENV_PKG_1
RUN apt-get install -y ${ENV_PKG_2}

FROM ubuntu:18.04
RUN apt-get update
RUN apt-get install -y git
RUN apt-get install -y git
ENV ENV_PKG_3=git
RUN apt-get install -y $ENV_PKG_3
