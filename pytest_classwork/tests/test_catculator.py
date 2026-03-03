import sys
import os
import pytest
import calculator

sys.path.append(os.path.abspath(os.path.join(os.path.dirname(__file__), '..')))


def test_add():
    assert calculator.add(2, 3) == 5


assert calculator.add(-1, 1) == 0
assert calculator.add(-1, -1) == -2


def test_subtract():
    assert calculator.subtract(10, 5) == 5

assert calculator.subtract(-1, -1) == 0
assert calculator.subtract(-1, 1) == -2

def test_multiply():
    assert calculator.multiply(3,4)==12
    assert calculator.multiply(-1,1)==-1
    assert calculator.multiply(0,10)==0
def test_divide():
    assert calculator.divide(10,2)==5
    assert calculator.divide(-4,2)==-2
    assert calculator.divide(5,2)==2.5


@pytest.mark.parametrize(
    "base, exponent, expected",
    [
        (2, 3, 8),
        (1, 5, 1),
        (0, 5, 0),
        (5, 0, 1),
        (-2, 3, -8),
        (2, -2, 0.25),
    ]
)
def test_power(base, exponent, expected):
    assert calculator.power(base, exponent) == expected

