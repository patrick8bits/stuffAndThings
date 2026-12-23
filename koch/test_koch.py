import unittest
from build import edge, integrate, OUT, POINT, UNIT, LEVEL


class KochTests(unittest.TestCase):
    def test_classic(self):
        points = list(edge(0j, 1+0j, 3, 1)) + [1+0j]
        self.assertAlmostEqual(points[2], .5 - 3**.5/6 * 1j)
        for a, b in zip(points, points[1:]):
            self.assertAlmostEqual(abs(a-b), 1/3)

    def test_perimeter(self):
        for divisor in (2.01, 2.5, 2.99, 3):
            points = list(edge(0j, 1+0j, divisor, 4)) + [1+0j]
            self.assertAlmostEqual(sum(abs(a-b) for a,b in zip(points,points[1:])),
                                   (2-2/divisor)**4)

    def test_all_render_levels(self):
        data = (OUT / "edges.bin").read_bytes()
        self.assertEqual(len(data), 100 * 4**LEVEL * POINT.size)
        for i in range(100):
            for n in range(LEVEL+1):
                for j, p in enumerate(edge(0j, 1+0j, (201+i)/100, n)):
                    offset = (i * 4**LEVEL + j * 4**(LEVEL-n)) * POINT.size
                    x,y = POINT.unpack_from(data, offset)
                    self.assertLess(abs(p-complex(x,y)/UNIT), 1/UNIT)

    def test_homepage(self):
        home = '<a href="/qr.html">QR Generator</a>\r\n<section><a href="/inventory.html">X</a>\r\n</section>'
        updated = integrate(home)
        self.assertEqual(updated.count('href="/koch.html"'), 2)
        self.assertEqual(integrate(updated), updated)
        self.assertNotIn('\n',updated.replace('\r\n',''))
        with self.assertRaises(ValueError):
            integrate('<main>unknown</main>')
