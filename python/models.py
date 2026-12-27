"""Модели домена: Address, Product."""

from dataclasses import dataclass


@dataclass
class Address:
    city: str
    street: str
    house: str


@dataclass
class Product:
    name: str
    price: float
    warehouse: Address