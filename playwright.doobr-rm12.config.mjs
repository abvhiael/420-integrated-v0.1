import {defineConfig,devices} from '@playwright/test';
export default defineConfig({
 testDir:'./tests/browser', timeout:60000, expect:{timeout:15000},retries:0,workers:1,fullyParallel:false,
 use:{baseURL:'https://localhost:8769',ignoreHTTPSErrors:true,trace:'off',screenshot:'off',video:'off'},
 projects:[
  {name:'desktop-keyboard',testMatch:/doobr-rm12-(shared|desktop)\.spec\.mjs$/,use:{...devices['Desktop Chrome']}},
  {name:'mobile-touch',testMatch:/doobr-rm12-shared\.spec\.mjs$/,use:{...devices['Pixel 7']}}
 ],
 webServer:{command:'PYTHONPATH=. python tests/browser/doobr_rm12_server.py',url:'https://localhost:8769/private/',ignoreHTTPSErrors:true,reuseExistingServer:false,timeout:90000}
});
