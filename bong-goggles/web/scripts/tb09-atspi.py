"""Query the real Linux AT-SPI accessibility bus."""
import json, sys, time
import pyatspi
expected=set(sys.argv[1:])
deadline=time.monotonic()+40
while time.monotonic()<deadline:
    found={}
    stack=[pyatspi.Registry.getDesktop(0)]
    visited=0
    while stack and visited<20000:
        node=stack.pop()
        visited+=1
        try:
            name=node.name
            if name in expected:
                found[name]={"name":name,"role":node.getRoleName()}
            stack.extend(node.getChildAtIndex(i) for i in range(node.childCount-1,-1,-1))
        except Exception:
            continue
        if set(found)==expected:
            print(json.dumps({"source":"Linux AT-SPI accessibility bus","matches":list(found.values())},indent=2))
            sys.exit(0)
    time.sleep(.5)
raise SystemExit("AT-SPI missing expected accessible names: "+repr(sorted(expected-set(found))))
