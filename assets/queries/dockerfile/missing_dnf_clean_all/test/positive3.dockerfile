FROM fedora:39
ARG ARG_PKG_1=httpd
ARG ARG_PKG_2=httpd
RUN dnf install -y $ARG_PKG_1
RUN dnf install -y ${ARG_PKG_2}
ENV ENV_PKG_1=nginx
ENV ENV_PKG_2=nginx
RUN dnf install -y $ENV_PKG_1
RUN dnf install -y ${ENV_PKG_2}
RUN dnf install -y git
RUN dnf install -y git
ENV ENV_PKG_3=git
RUN dnf install -y $ENV_PKG_3
