FROM apache/spark-py:3.5.1
USER root
WORKDIR /opt/workdir
RUN pip install --no-cache-dir pyarrow
USER spark
CMD ["bash"]