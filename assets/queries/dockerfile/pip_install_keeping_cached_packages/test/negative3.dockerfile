FROM python:3.12
RUN pip install --no-cache .
RUN pip install --no-cache --upgrade pip && \
    pip install --no-cache nibabel pydicom matplotlib pillow
RUN python -m pip install --no-cache requests==2.31.0
RUN pip3 install --no-cache requests==2.31.0
RUN bash -c "pip install requests --no-cache-dir"
RUN sh -c 'pip install requests --no-cache'
RUN ["pip3", "install", "requests==2.31.0", "--no-cache"]
CMD ["cat", "/etc/os-release"]
