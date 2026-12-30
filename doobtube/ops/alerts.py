"""Evaluate bounded operator metrics samples; alert delivery is external.

Use adjacent observations from the same replica over a 5 minute interval.
Never include request data or operator credentials in an alert.
"""
from doobtube.ops.telemetry import OPERATIONS

ELIGIBLE=("feed","playback","live_view","upload","broadcast","owner")
def evaluate(previous,current,*,elapsed_seconds,readiness_failures,capacity_high_samples,backup_age_seconds):
    for n in (elapsed_seconds,readiness_failures,capacity_high_samples,backup_age_seconds):
        if type(n) is not int or n<0:raise ValueError("nonnegative integer sample required")
    alerts=[]
    if readiness_failures>=3:alerts.append("READINESS_DEGRADED")
    if capacity_high_samples>=10:alerts.append("CONNECTION_SATURATION")
    if backup_age_seconds>900:alerts.append("BACKUP_RPO_EXCEEDED")
    a,b=previous["operations"],current["operations"]
    if a["instance_id"]!=b["instance_id"]:
        return {"alerts":alerts+["REPLICA_RESTARTED"],"window_valid":False}
    totals={"requests":0,"server_error":0,"incomplete":0}
    for key in ELIGIBLE:
        for count in totals:
            old,new=a["routes"][key][count],b["routes"][key][count]
            if type(old) is not int or type(new) is not int or not 0<=old<=new:
                return {"alerts":alerts+["COUNTER_RESET"],"window_valid":False}
            totals[count]+=new-old
    if elapsed_seconds<300 or elapsed_seconds>360:return {"alerts":alerts,"window_valid":False}
    n=totals["requests"];errors=totals["server_error"]+totals["incomplete"]
    if errors>n:return {"alerts":alerts+["COUNTER_INCONSISTENT"],"window_valid":False}
    if n>=100 and errors*100>n:alerts.append("RELAY_ERROR_BUDGET")
    old=previous["counters"].get("jobs_failed_total",0);new=current["counters"].get("jobs_failed_total",0)
    if type(old) is int and type(new) is int and new>old:alerts.append("WORKER_FAILURE_GROWTH")
    return {"alerts":alerts,"window_valid":True,"eligible_requests":n,"failed_requests":errors}
