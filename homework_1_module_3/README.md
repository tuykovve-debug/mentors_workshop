
# Запуск контейнера и монтирование
docker run -it --rm `
  --name hw03_pyspark_container `
-v "${PWD}:/opt/workdir" `
  apache/spark-py:v3.4.0 `
bash
# Перейти в директорию с проектом
# Запуск yspark - скрипта
/opt/spark/bin/spark-submit --master local[*] src/mart_city_top_products.py
