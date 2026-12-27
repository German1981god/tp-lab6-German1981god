import sqlite3
import pytest
from python.context_managers import db_transaction, create_table, timer
from python.exceptions import StorageError


def test_commit_on_success(tmp_path):
    db = str(tmp_path / "test.db")
    with db_transaction(db) as conn:
        create_table(conn)
        conn.execute("INSERT INTO products (name, price) VALUES (?, ?)", ("Кофе", 350.0))
    with db_transaction(db) as conn:
        rows = conn.execute("SELECT name FROM products").fetchall()
    assert rows == [("Кофе",)]


def test_rollback_on_error(tmp_path):
    db = str(tmp_path / "test.db")
    with db_transaction(db) as conn:
        create_table(conn)
    with pytest.raises(RuntimeError):
        with db_transaction(db) as conn:
            conn.execute("INSERT INTO products (name, price) VALUES (?, ?)", ("Чай", 100.0))
            raise RuntimeError("сбой")
    with db_transaction(db) as conn:
        rows = conn.execute("SELECT name FROM products").fetchall()
    assert rows == []


def test_connection_closed_after_error(tmp_path):
    db = str(tmp_path / "test.db")
    conn_ref = None
    with pytest.raises(RuntimeError):
        with db_transaction(db) as conn:
            conn_ref = conn
            raise RuntimeError("сбой")
    with pytest.raises(sqlite3.ProgrammingError):
        conn_ref.execute("SELECT 1")


def test_storage_error_on_bad_path():
    with pytest.raises(StorageError):
        with db_transaction("Z:/definitely/no/such/dir/app.db") as conn:
            pass


def test_timer_prints(capsys):
    with timer():
        pass
    out = capsys.readouterr().out
    assert "Прошло" in out