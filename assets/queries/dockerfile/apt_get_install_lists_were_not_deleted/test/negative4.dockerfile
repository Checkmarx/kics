FROM busyboxneg5
RUN DEBIAN_FRONTEND=noninteractive apt-get install -y python \
  && rm -rf /var/lib/apt/lists/*

FROM busyboxneg6
RUN NOTE="two words" apt-get install -y python \
  && rm -rf /var/lib/apt/lists/*

FROM busyboxneg7
RUN NOTE='two words' DEBIAN_FRONTEND=noninteractive apt-get install -y python \
  && rm -rf /var/lib/apt/lists/*
