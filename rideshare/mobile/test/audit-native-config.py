#!/usr/bin/env python3
import json, pathlib, plistlib, sys, xml.etree.ElementTree as ET
platform=sys.argv[1]; source=pathlib.Path(sys.argv[2]); output=pathlib.Path(sys.argv[3])
forbidden={'android.permission.ACCESS_BACKGROUND_LOCATION','android.permission.FOREGROUND_SERVICE_LOCATION','android.permission.READ_CONTACTS','android.permission.RECORD_AUDIO','android.permission.READ_PHONE_STATE','android.permission.READ_EXTERNAL_STORAGE','android.permission.WRITE_EXTERNAL_STORAGE','android.permission.RECEIVE_BOOT_COMPLETED','android.permission.SCHEDULE_EXACT_ALARM'}
if platform=='android':
    root=ET.parse(source).getroot(); a='{http://schemas.android.com/apk/res/android}'
    permissions={e.get(a+'name') for e in root if e.tag.startswith('uses-permission')}
    assert not permissions & forbidden, permissions & forbidden
    app=root.find('application')
    assert app.get(a+'allowBackup')=='false'
    assert app.get(a+'usesCleartextTraffic')=='false'
    assert root.get('package')=='org.integrated420.liftd.preview'
    report={'platform':platform,'permissions':sorted(permissions),'cleartext':False,'backup':False}
else:
    info=plistlib.loads(source.read_bytes())
    assert info['CFBundleIdentifier']=='org.integrated420.liftd.preview'
    assert not info.get('NSAppTransportSecurity',{}).get('NSAllowsArbitraryLoads',False)
    assert 'location' not in info.get('UIBackgroundModes',[])
    assert 'NSLocationAlwaysAndWhenInUseUsageDescription' not in info
    assert 'NSLocationAlwaysUsageDescription' not in info
    report={'platform':platform,'ats':True,'background_location':False,'bundle':info['CFBundleIdentifier']}
output.write_text(json.dumps(report,indent=2)+'\n')
