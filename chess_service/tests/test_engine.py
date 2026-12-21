"""Smoke tests for the custom decision-making algorithm."""
import unittest
import chess
from engine import choose_move, static_eval_white


class EngineTests(unittest.TestCase):
    def test_legal_move_preserves_board(self):
        board = chess.Board()
        old_fen = board.fen()
        for difficulty in ("beginner", "intermediate", "advanced"):
            choice = choose_move(board, difficulty)
            self.assertIn(choice.move, board.legal_moves)
            self.assertGreaterEqual(choice.nodes, 1)
            self.assertEqual(board.fen(), old_fen, "Search must restore every push")

    def test_extra_queen_improves_material_evaluation(self):
        board = chess.Board()
        start_score = static_eval_white(board)
        board.remove_piece_at(chess.D8)  # Remove Black's queen.
        self.assertGreater(static_eval_white(board), start_score + 800)

    def test_invalid_difficulty_is_rejected(self):
        with self.assertRaises(ValueError):
            choose_move(chess.Board(), "unlimited")

    def test_terminal_game_does_not_choose_move(self):
        board = chess.Board()
        for move in ("f2f3", "e7e5", "g2g4", "d8h4"):
            board.push_uci(move)
        self.assertTrue(board.is_checkmate())
        with self.assertRaises(ValueError):
            choose_move(board)


if __name__ == "__main__":
    unittest.main()
