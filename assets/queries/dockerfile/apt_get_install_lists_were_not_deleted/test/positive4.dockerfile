FROM ubuntu:22.04
ARG ARG_PKG_1=curl=7.81.0
ARG ARG_PKG_2=curl=7.81.0
RUN apt-get install -y $ARG_PKG_1
RUN apt-get install -y ${ARG_PKG_2}
ENV ENV_PKG_1=wget=1.21.2
ENV ENV_PKG_2=wget=1.21.2
RUN apt-get install -y $ENV_PKG_1
RUN apt-get install -y ${ENV_PKG_2}
RUN apt-get install -y git=1.2.3
RUN apt-get install -y git=1.2.3
ENV ENV_PKG_3=git=1.2.3
RUN apt-get install -y $ENV_PKG_3
