"""Run the isolated publication with actual Playwright browser engines."""
import argparse, json, threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
p=argparse.ArgumentParser();p.add_argument('dist',type=Path);p.add_argument('--browser',choices=['chromium','firefox','webkit'],required=True);p.add_argument('--executable');p.add_argument('--screenshot-dir',type=Path);args=p.parse_args()
server=ThreadingHTTPServer(('127.0.0.1',0),partial(SimpleHTTPRequestHandler,directory=str(args.dist.resolve())))
threading.Thread(target=server.serve_forever,daemon=True).start()
try:
 with sync_playwright() as pw:
  browser=getattr(pw,args.browser).launch(headless=True,**({'executable_path':args.executable} if args.executable else {}))
  results=[]
  for width,height in [(1920,900),(1024,768),(390,844)]:
   page=browser.new_page(viewport={'width':width,'height':height},reduced_motion='reduce');errors=[]
   page.on('pageerror',lambda e:errors.append(str(e)));page.on('response',lambda r:errors.append(str(r.status)+' '+r.url) if r.status>=400 and not r.url.endswith('/favicon.ico') else None)
   page.goto(f'http://127.0.0.1:{server.server_port}/games/baccarat/')
   page.wait_for_function("document.querySelectorAll('#chips button').length===7",timeout=15000)
   page.wait_for_function("[...document.images].filter(i=>!i.hidden).every(i=>i.complete&&i.naturalWidth>0)")
   assert page.locator('.scene').evaluate("e=>getComputedStyle(e).backgroundImage.includes('baccarat-wallpaper.png')")
   assert page.locator('a.return').get_attribute('href')=='/games'
   assert page.locator('#balance').inner_text()=='5000.00'
   page.locator('[data-choice=PLAYER]').click();page.locator('#chips button[data-value="25"]').click();page.locator('#plus').click();assert page.locator('#reserved').inner_text()=='25.00';page.locator('#undo').click();assert page.locator('#reserved').inner_text()=='0.00';page.locator('#plus').click()
   page.locator('#deal').click();page.locator('#next').wait_for(state='visible',timeout=15000)
   assert page.locator('#player-cards img').count() in (2,3);assert page.locator('#banker-cards img').count() in (2,3)
   assert page.locator('#reserved').inner_text()=='0.00';assert page.locator('#history li').count()==1
   if args.screenshot_dir:
    args.screenshot_dir.mkdir(parents=True,exist_ok=True);page.screenshot(path=str(args.screenshot_dir/f'{args.browser}-{width}-settled.png'),full_page=True)
   page.locator('#next').click();assert page.locator('#player-cards img').count()==0;page.locator('#repeat').click();assert page.locator('#reserved').inner_text()=='25.00';page.locator('#clear').click();assert page.locator('#reserved').inner_text()=='0.00'
   for name in ['rules','info','settings']:
    page.locator('#'+name).click();assert page.locator('#'+name+'-dialog').evaluate('(d)=>d.open')
    if name=='settings':
     page.select_option('#avatar-setting','25');page.select_option('#back-setting','red');page.select_option('#felt-setting','blue');assert page.locator('#avatar').get_attribute('src').endswith('avatar-25-mystery-guest.png');assert page.locator('#play').evaluate("(e)=>e.classList.contains('custom-felt')")
    page.locator('#'+name+'-dialog form button').click()
   message='<b>literal table message</b>'
   page.locator('#message').fill(message)
   page.locator('#chat-form button').click()
   expect(page.locator('#messages p').last).to_have_text('You: '+message,timeout=5000)
   expect(page.locator('#message')).to_have_value('')
   assert page.locator('#messages b').count()==0
   assert page.evaluate('document.documentElement.scrollWidth<=innerWidth')
   if width>780:
    assert page.locator('.sidebar').bounding_box()['x']>page.locator('.stage').bounding_box()['x']
   page.wait_for_function("[...document.images].filter(i=>!i.hidden).every(i=>i.complete&&i.naturalWidth>0)")
   if width>780:
    stage=page.locator('.stage').bounding_box();play=page.locator('.play').bounding_box();assert play['y']>=stage['y']+stage['height']*.55,(stage,play)
   if width==1920:
    page.emulate_media(reduced_motion='no-preference');page.locator('#settings').click();page.locator('#animation-setting').check();page.locator('#settings-dialog form button').click();page.locator('#deal').click();page.locator('img[alt="Face-down card"]').wait_for(state='visible',timeout=5000);assert page.locator('img[alt="Face-down card"]').get_attribute('src').endswith('card-back-red.png');page.locator('#next').wait_for(state='visible',timeout=15000);assert page.locator('#history li').count()==2
   assert not errors,errors
   if args.screenshot_dir:
    args.screenshot_dir.mkdir(parents=True,exist_ok=True);page.screenshot(path=str(args.screenshot_dir/f'{args.browser}-{width}.png'),full_page=True)
   results.append({'viewport':[width,height],'passed':True});page.close()
  browser.close();print(json.dumps({'browser':args.browser,'results':results}))
finally:server.shutdown();server.server_close()
