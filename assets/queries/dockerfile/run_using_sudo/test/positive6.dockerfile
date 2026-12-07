FROM ubuntu:22.04
ARG ARG_PKG_1=curl
ARG ARG_PKG_2=curl
RUN sudo apt-get install -y $ARG_PKG_1
RUN sudo apt-get install -y ${ARG_PKG_2}
ENV ENV_PKG_1=wget
ENV ENV_PKG_2=wget
RUN sudo apt-get install -y $ENV_PKG_1
RUN sudo apt-get install -y ${ENV_PKG_2}
RUN sudo apt-get install -y git
RUN sudo apt-get install -y git
ENV ENV_PKG_3=git
RUN sudo apt-get install -y $ENV_PKG_3
