"""Иерархия пользовательских исключений."""


class AppError(Exception):
    """Базовое исключение приложения."""
    pass


class ValidationError(AppError):
    def __init__(self, field: str, message: str) -> None:
        self.field = field
        self.message = message
        super().__init__(f"{field}: {message}")


class NotFoundError(AppError):
    def __init__(self, entity: str, identifier: str) -> None:
        self.entity = entity
        self.identifier = identifier
        super().__init__(f"{entity} не найден: {identifier}")


class StorageError(AppError):
    def __init__(self, operation: str, cause: Exception | None = None) -> None:
        self.operation = operation
        self.cause = cause
        message = f"Ошибка хранилища при {operation}"
        if cause is not None:
            message += f": {cause}"
        super().__init__(message)