#!/usr/bin/env python3
from pathlib import Path

from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / "landing" / "ogp-source.html"
OUTPUT = ROOT / "landing" / "assets" / "ogp.png"


with sync_playwright() as playwright:
    browser = playwright.chromium.launch(headless=True)
    page = browser.new_page(viewport={"width": 1200, "height": 630})
    page.goto(SOURCE.as_uri(), wait_until="networkidle")
    page.screenshot(path=str(OUTPUT), full_page=False)
    browser.close()

print(OUTPUT)
