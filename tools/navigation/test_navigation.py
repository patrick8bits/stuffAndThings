"""Dependency-free checks for installed pages and shared menu assets."""
import unittest
from html.parser import HTMLParser
from install import ROOT, PAGES, plan, patch


class Navigation(HTMLParser):
    def __init__(self):
        super().__init__()
        self.links, self.current, self.ids = [], [], []
        self.inside = False

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if 'id' in a:
            self.ids.append(a['id'])
        if tag == 'nav' and a.get('id') == 'll-links':
            self.inside = True
        if self.inside and tag == 'a':
            self.links.append(a['href'])
            if a.get('aria-current') == 'page':
                self.current.append(a['href'])

    def handle_endtag(self, tag):
        if tag == 'nav':
            self.inside = False


class NavigationTests(unittest.TestCase):
    def test_current(self):
        self.assertEqual(list(plan(ROOT)), [])

    def test_routes(self):
        expected = {"/" if name == "index" else f"/{name}.html" for name in PAGES}
        expected.add("https://github.com/patrick8bits/stuffAndThings")
        for name in PAGES:
            with self.subTest(page=name):
                html = (ROOT / "web" / (name+".html")).read_text(encoding="utf8")
                nav = Navigation()
                nav.feed(html)
                self.assertCountEqual(nav.links, expected)
                self.assertEqual(nav.current, ["/" if name=="index" else f"/{name}.html"])
                for key in ["ll-content","ll-links","ll-foot","ll-bar"]:
                    self.assertEqual(nav.ids.count(key), 1)
                if name == "koch":
                    self.assertEqual(nav.ids.count("source"), 1)
                crlf = html.replace("\n","\r\n")
                self.assertEqual(patch(crlf, name), crlf)

    def test_unknown_layout(self):
        with self.assertRaises(ValueError):
            patch("<main>Unrecognized page</main>", "index")
