"""Validate JSON request handling and legal move replay."""
import unittest
import chess
from app import ClientError, MAX_PLIES, play, replay, state


class APIValidationTests(unittest.TestCase):
    def test_new_state(self):
        current = state(chess.Board(), [])
        self.assertEqual(current["turn"], "white")
        self.assertIn("e2e4", current["legal_moves"])
        self.assertFalse(current["finished"])

    def test_player_move_gets_computer_reply(self):
        result = play({"moves": [], "move": "e2e4", "difficulty": "beginner"})
        self.assertEqual(result["turn"], "white")
        self.assertEqual(len(result["moves"]), 2)
        self.assertEqual(result["moves"][0], "e2e4")
        self.assertIn("computer", result["last_move"])
        # Replay is server-side; the resulting position must be valid.
        self.assertEqual(result["fen"], replay(result["moves"]).fen())

    def test_illegal_moves_rejected(self):
        for history in (["e2e5"], ["a1a8"], "not a list", ["e2e4", "e2e4"]):
            with self.subTest(history=history), self.assertRaises(ClientError):
                replay(history)

    def test_move_history_limit(self):
        with self.assertRaises(ClientError):
            replay(["e2e4"] * (MAX_PLIES + 1))

    def test_black_cannot_be_human(self):
        with self.assertRaises(ClientError):
            play({"moves": ["e2e4"], "move": "e7e5"})

    def test_unsafe_difficulty_rejected(self):
        with self.assertRaises(ClientError):
            play({"moves": [], "move": "e2e4", "difficulty": "depth-999"})


if __name__ == "__main__":
    unittest.main()
