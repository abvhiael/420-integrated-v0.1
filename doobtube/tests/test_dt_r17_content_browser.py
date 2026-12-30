"""DT-R17 browser content presentation: non-executable text and no owner image fetch."""
import unittest
from urllib.parse import urlsplit
from doobtube.tests.test_dt_r16_browser import OwnerFixture, ORIGIN, ID, A, ENGINE, wallet_script, wait
from playwright.sync_api import sync_playwright

TITLE = 'Review <sample> & "quoted" café'
IMAGE_PATH = "/qualification/unused-owner-thumbnail.jpg"

class ContentFixture(OwnerFixture):
    def asset(self,id=ID,owner=A):
        return dict(super().asset(id,owner), title=TITLE, description=TITLE,
                    thumbnail_url=ORIGIN+IMAGE_PATH, poster_url=ORIGIN+IMAGE_PATH,
                    thumbnail={"url":ORIGIN+IMAGE_PATH}, poster={"url":ORIGIN+IMAGE_PATH})

class ContentTests(unittest.TestCase):
    def test_metadata_is_literal_and_thumbnail_not_adopted(self):
        with sync_playwright() as pw:
            browser=getattr(pw,ENGINE).launch()
            page=browser.new_page()
            page.set_default_timeout(12000)
            page.add_init_script(wallet_script())
            fixture=ContentFixture();requests=[];errors=[]
            page.on("request",lambda request:requests.append(request.url))
            page.on("pageerror",lambda error:errors.append(str(error)))
            page.route(ORIGIN+"/**",fixture.route)
            page.goto(ORIGIN+"/#/home")
            card=page.locator("#feed-grid a").first
            card.wait_for()
            self.assertEqual(card.locator("strong").text_content(),TITLE)
            self.assertEqual(card.locator("strong").locator("*").count(),0)
            self.assertEqual(card.get_attribute("href"),"#/watch/"+ID)
            page.locator('[data-route="search"]').click()
            page.locator("#search-query").fill("review")
            page.locator("#search-form button").click()
            card=page.locator("#search-results a").first;card.wait_for()
            self.assertEqual(card.locator("strong").text_content(),TITLE)
            card.click()
            wait(page,"document.querySelector('#watch-state').textContent==='PUBLISHED'")
            self.assertEqual(page.locator("#watch-name").text_content(),TITLE)
            self.assertEqual(page.locator("#watch-name *").count(),0)
            self.assertIsNone(page.locator("#player").get_attribute("poster"))
            page.locator("#watch-creator").click()
            card=page.locator("#creator-items a").first;card.wait_for()
            self.assertEqual(card.locator("strong").text_content(),TITLE)
            page.locator("#connect-wallet").click()
            wait(page,"document.querySelector('#wallet-state').textContent.includes('Wallet verified')")
            page.locator('[data-route="library"]').click()
            card=page.locator("#library-grid a").first;card.wait_for()
            self.assertEqual(card.locator("strong").text_content(),TITLE)
            self.assertEqual(card.locator("strong *").count(),0)
            self.assertEqual(page.locator("img:not([src='./doobtube-logo.webp'])").count(),0)
            self.assertFalse(any(urlsplit(url).path==IMAGE_PATH for url in requests))
            self.assertEqual(errors,[])
            browser.close()
