#!/usr/bin/env python3
"""Measure coordinated lightweight worker batches against native goroutines."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile
import bench_dynamic as bench

ROOT=Path(__file__).resolve().parent
SOURCES=ROOT/'benchmarks/fiber_worker_batches'

def expected(name,count):
    if name!='fiber_worker_batches':raise ValueError(name)
    return count*25000*24999//2+25000*count*(count-1)//2

def main():
    view=Path(tempfile.mkdtemp(prefix='able-fiber-worker-input-',dir='/var/tmp'))
    shutil.copy2(SOURCES/'fiber_worker_batches.able',view)
    shutil.copy2(ROOT/'benchmarks/dynamic/DynamicBench.java',view)
    bench.SOURCES=view
    bench.COUNTS,bench.EXTRA_COUNTS={'fiber_worker_batches':64},{}
    bench.expected,bench.program=expected,lambda source:source
    os.environ['ABLE_SOURCE_ROOT_ONLY']='1'
    if '--go-source-root' not in sys.argv:sys.argv+=['--go-source-root',str(SOURCES)]
    original=shutil.rmtree
    retained=[]
    def retain(directory,*args,**kwargs):
        if Path(directory).name.startswith('able-graal-link-bench-'):
            retained.append(str(directory));return
        return original(directory,*args,**kwargs)
    shutil.rmtree=retain
    try:bench.main()
    finally:shutil.rmtree=original
    output=Path(sys.argv[sys.argv.index('--output')+1]);report=json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),source_view=str(view),retained_directories=retained,oracle='Independent sum n*25000*24999//2+25000*n*(n-1)//2',scope='Each call starts n workers, waits for their ready messages, closes a shared release channel and joins every result; ordinary native Go goroutines use a WaitGroup and distinct result slots',performance_qualification='Requires quiet admission, independent cohorts and JIT phase checks')
    output.write_text(json.dumps(report,indent=2)+'\n')

if __name__=='__main__':main()
