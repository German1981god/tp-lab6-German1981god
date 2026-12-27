import pytest
from python.exceptions import AppError, ValidationError, NotFoundError, StorageError


def test_validation_is_app_error():
    assert issubclass(ValidationError, AppError)


def test_validation_fields():
    e = ValidationError("age", "negative")
    assert e.field == "age"
    assert e.message == "negative"
    assert "age: negative" in str(e)


def test_not_found_fields():
    e = NotFoundError("Product", "42")
    assert e.entity == "Product"
    assert e.identifier == "42"


def test_storage_cause():
    cause = ValueError("boom")
    e = StorageError("открытие БД", cause)
    assert e.operation == "открытие БД"
    assert e.cause is cause


def test_catch_all_via_base():
    with pytest.raises(AppError):
        raise NotFoundError("User", "1")