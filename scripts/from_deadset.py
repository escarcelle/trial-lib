#!/usr/bin/env python3
"""Gives a repository that deadset checks the names of potence.

  python3 to_potence.py            shows what it would do and changes nothing
  python3 to_potence.py --write    does it

Run it in the root of a checkout. It renames the settings files (deadset.json, deadset-ignore.json,
deadset-baseline.json, deadset-edges.json) wherever they lie, writes the new codes, refs and language
id into them, and changes each `deadset:ignore` note in the code with its codes. A repository with none
of these is left as it is. It ends with the other lines that name deadset, for a person to look at.
"""
import pathlib
import re
import subprocess
import sys

WRITE = '--write' in sys.argv[1:]
FILES = {'deadset.json', 'deadset-ignore.json', 'deadset-baseline.json', 'deadset-edges.json'}
KEYS = 'test_files|entry_files|component_extensions|disabled_conventions|injection_registrations|lifecycle_contracts|serializers|roots_complete'
CODE = re.compile(r'\bDS(?=[0-9]{2}(?:[0-9]{2})?\b)')
SETTINGS = [
    (CODE, 'PT'), (re.compile(r'(?<![A-Za-z])ts://'), 'js://'), (re.compile(r'"ts"'), '"js"'),
    (re.compile(r'(?<![A-Za-z])ts\.(?=(?:' + KEYS + r')\b)'), 'js.'), (re.compile('deadset'), 'potence'), (re.compile('Deadset'), 'Potence'),
]
MARK = re.compile(r'\bdeadset:(?=ignore|disable|enable)')


def git(*args):
    return subprocess.run(('git', *args), capture_output=True, text=True, check=True).stdout


def main():
    files = [f for f in git('ls-files', '-z').split('\0') if f]
    settings = marks = 0
    left = []
    for name in files:
        path = pathlib.Path(name)
        if path.is_symlink() or not path.is_file():
            continue
        try:
            old = path.read_bytes().decode()
        except UnicodeDecodeError:
            continue
        if 'deadset' not in old.lower() and path.name not in FILES:
            continue
        if path.name in FILES:
            new = old
            for pattern, to in SETTINGS:
                new = pattern.sub(to, new)
            target = path.with_name(path.name.replace('deadset', 'potence'))
            if target.exists():
                sys.exit(f'{target} is there already. Nothing was changed after {settings} settings files.')
            settings += 1
            print(f'{name} -> {target}')
            if WRITE:
                path.write_bytes(new.encode())
                git('mv', name, str(target))
            continue
        lines = old.split('\n')
        for i, line in enumerate(lines):
            if MARK.search(line):
                marks += 1
                lines[i] = CODE.sub('PT', MARK.sub('potence:', line))
            if 'deadset' in lines[i].lower():
                left.append(f'{name}:{i + 1}: {lines[i].strip()[:150]}')
        new = '\n'.join(lines)
        if WRITE and new != old:
            path.write_bytes(new.encode())
    print(f'{settings} settings files and {marks} notes in the code {"changed" if WRITE else "to change"}')
    if left:
        print(f'{len(left)} other lines name deadset. Look at each:')
        print('\n'.join('  ' + x for x in left[:60]))


main()
