FROM python:3.12
ARG ARG_PKG_1=requests
ARG ARG_PKG_2=requests
RUN pip install $ARG_PKG_1
RUN pip install ${ARG_PKG_2}
ENV ENV_PKG_1=flask
ENV ENV_PKG_2=flask
RUN pip install $ENV_PKG_1
RUN pip install ${ENV_PKG_2}
RUN pip install django
RUN pip install django
ENV ENV_PKG_3=django
RUN pip install $ENV_PKG_3
