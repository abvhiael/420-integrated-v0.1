"""Focused browser qualification of the isolated BAC-02 publication, not gameplay."""
import argparse, hashlib, json, os, threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright

p=argparse.ArgumentParser(); p.add_argument('output',type=Path); p.add_argument('--browser',default='chromium',choices=['chromium','firefox','webkit']); p.add_argument('--executable'); p.add_argument('--screenshot',type=Path); args=p.parse_args()
root=args.output.resolve(); folder=root/'assets/games/baccarat'; manifest=json.loads((folder/'asset-manifest.json').read_text()); expected=manifest['assets']; assert len(expected)==177
for a in expected: assert hashlib.sha256((folder/a['path']).read_bytes()).hexdigest()==a['sha256'],a['path']
class Quiet(SimpleHTTPRequestHandler):
 def log_message(self,*a): pass
server=ThreadingHTTPServer(('127.0.0.1',0),partial(Quiet,directory=str(root)));threading.Thread(target=server.serve_forever,daemon=True).start()
try:
 with sync_playwright() as pw:
  browser=getattr(pw,args.browser).launch(headless=True,**({'executable_path':args.executable} if args.executable else {})); errors=[]; results=[]
  for width,height in [(1920,900),(1024,768),(390,844)]:
   page=browser.new_page(viewport={'width':width,'height':height});page.on('pageerror',lambda e:errors.append(str(e)));page.on('response',lambda r:errors.append(f'{r.status} {r.url}') if r.status>=400 and not r.url.endswith('/favicon.ico') else None)
   page.goto(f'http://127.0.0.1:{server.server_port}/core/baccarat-artwork-preview.html');page.wait_for_function("document.querySelectorAll('#gallery img').length===177 && [...document.images].every(i=>i.complete&&i.naturalWidth>0)")
   assert page.locator('#avatar option').count()==25;assert page.locator('#back option').count()==8;assert page.locator('#felt option').count()==5
   for option in ['green','red','purple','blue','black']:
    page.select_option('#felt',option);page.wait_for_function("c=>document.getElementById('table').src.endsWith('/felt-'+c+'.png')&&document.getElementById('table').complete&&document.getElementById('table').naturalWidth>0",arg=option)
   page.select_option('#avatar','25');page.select_option('#back','red');page.wait_for_function("document.getElementById('portrait').src.endsWith('avatar-25-mystery-guest.png')&&document.getElementById('card').src.endsWith('card-back-red.png')&&[...document.images].every(i=>i.complete&&i.naturalWidth>0)")
   assert page.evaluate('document.documentElement.scrollWidth<=innerWidth');assert not errors,errors
   results.append({'viewport':[width,height],'images':177,'feltChoices':5,'avatars':25,'backs':8,'overflow':False})
   if args.screenshot and width==1920:page.screenshot(path=str(args.screenshot),full_page=True)
   page.close()
  browser.close();print(json.dumps({'browser':args.browser,'results':results,'errors':errors,'verifiedSha256':len(expected)}))
finally: server.shutdown();server.server_close()
