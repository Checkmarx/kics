ARG BUILD_DIR=build

FROM alpine:3.19
LABEL Vendor="KICS"
ENV APP_VERSION 1.6.0

RUN	git clone https://example.com/app.git \
	&& cd app-src \
	&& git checkout rel/v$APP_VERSION \
	&& make

FROM alpine:3.18
ARG APP_DIR=app
RUN cd ${APP_DIR} && make install

FROM alpine:3.17
ARG BUILD_DIR
RUN cd $BUILD_DIR && make

FROM alpine:3.16
RUN cd src && make
