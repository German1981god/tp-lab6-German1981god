from python.generics import Box, first, map_list, filter_list, reduce_list


def test_box_get_and_unwrap():
    b = Box(10)
    assert b.get() == 10
    assert b.unwrap() == 10


def test_box_map():
    b = Box(10)
    assert b.map(lambda x: x * 2).get() == 20
    assert b.map(lambda x: str(x)).get() == "10"


def test_box_filter_true():
    assert Box(10).filter(lambda x: x > 5).get() == 10


def test_box_filter_false():
    assert Box(10).filter(lambda x: x < 5) is None


def test_first():
    assert first([1, 2, 3]) == 1
    assert first([]) is None


def test_map_filter_reduce():
    nums = [1, 2, 3, 4]
    assert map_list(nums, lambda x: x * 2) == [2, 4, 6, 8]
    assert filter_list(nums, lambda x: x % 2 == 0) == [2, 4]
    assert reduce_list(nums, 0, lambda acc, x: acc + x) == 10