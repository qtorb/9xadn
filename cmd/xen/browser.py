"""Synthetic report, no external traffic."""
from playwright.sync_api import sync_playwright
import os
import sys

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv("CHROMIUM"))
    for width in (320, 360, 1366):
        p = browser.new_page(viewport={"width": width, "height": 800})
        errors = []
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.context.set_offline(True)
        p.route("http://localhost/report", lambda route: route.fulfill(path=sys.argv[1], content_type="text/html"))
        p.goto("http://localhost/report")
        assert "365 / 365" in p.inner_text("#clock")
        p.click("#play")
        p.wait_for_timeout(400)
        p.click("#play")
        assert int(p.input_value("#time")) < 2920
        p.select_option("#arm", "1")
        p.click("summary")
        p.click("#end")
        assert "365 / 365" in p.inner_text("#clock")
        assert p.locator("#scores tr").count() == 11
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        assert not errors, errors
        print(width, "passed")
        p.close()
    browser.close()
