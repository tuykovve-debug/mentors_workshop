import time


def add(a, b):
    return a + b
def subtract(a, b):
    return a- b
def multiply(a, b):
    return a * b
def divide(a, b):
    if b == 0:
        raise ValueError("Cannot divide by zero")
    return a / b

    @pytest.mark.slow
    def test_heavy_computation(calc):
        time.sleep(5) # Симуляция долгой операции
        assert calc.multiply(1000, 1000) == 1000000