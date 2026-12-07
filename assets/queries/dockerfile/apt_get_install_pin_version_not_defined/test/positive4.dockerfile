FROM ubuntu:22.04
ARG ARG_PKG_1=curl
ARG ARG_PKG_2=curl
RUN apt-get install -y $ARG_PKG_1 && rm -rf /var/lib/apt/lists/*
RUN apt-get install -y ${ARG_PKG_2} && rm -rf /var/lib/apt/lists/*
ENV ENV_PKG_1=wget
ENV ENV_PKG_2=wget
RUN apt-get install -y $ENV_PKG_1 && rm -rf /var/lib/apt/lists/*
RUN apt-get install -y ${ENV_PKG_2} && rm -rf /var/lib/apt/lists/*
RUN apt-get install -y git && rm -rf /var/lib/apt/lists/*
RUN apt-get install -y git && rm -rf /var/lib/apt/lists/*
ENV ENV_PKG_3=git
RUN apt-get install -y $ENV_PKG_3 && rm -rf /var/lib/apt/lists/*
