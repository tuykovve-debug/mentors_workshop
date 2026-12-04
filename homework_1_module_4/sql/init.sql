-- Справочники
CREATE TABLE wells (
                       well_id INT PRIMARY KEY,
                       well_name VARCHAR(50),
                       field_name VARCHAR(50)
);

-- Данные добычи
CREATE TABLE production (
                            dt DATE,
                            well_id INT,
                            debit FLOAT,
                            downtime_hours FLOAT,
                            PRIMARY KEY (dt, well_id)
);

-- Телеметрия (датчики)
CREATE TABLE telemetry (
                           timestamp TIMESTAMP,
                           well_id INT,
                           pressure FLOAT,
                           temperature FLOAT,
                           power_consumption FLOAT,
                           vibration FLOAT,
                           current_amp FLOAT,
                           rpm FLOAT
);

-- Отказы
CREATE TABLE pump_failures (
                               dt DATE,
                               well_id INT,
                               failure_type VARCHAR(100)
);

-- Логистика
CREATE TABLE deliveries (
                            delivery_id SERIAL PRIMARY KEY,
                            route_id VARCHAR(50),
                            distance_km FLOAT,
                            volume FLOAT,
                            cost FLOAT,
                            delay_minutes INT,
                            weather_condition VARCHAR(50),
                            driver_name VARCHAR(100)
);

-- Наполнение (Пример)
INSERT INTO wells VALUES (1, 'Скважина-А1', 'Северное'), (2, 'Скважина-Б2', 'Южное');
INSERT INTO production VALUES ('2026-05-10', 1, 150.5, 0.5), ('2026-05-10', 2, 120.0, 2.1);