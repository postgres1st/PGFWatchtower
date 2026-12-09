import re, sys

# Drops the compose services and volumes for other databases from the dev compose files.
PAT = re.compile(r'^(ps|ps-init|mongo.*|mysql|valkey|sysbench(-ps)?|test_db_mysql|test_db_valkey)$')

USAGE = '''#  1. Server and client (the client registers the PostgreSQL service below):
#     docker compose -f docker-compose.yml --profile pmm --profile postgres up -d
'''

def strip(path, drop_volumes):
    try:
        lines = open(path).read().split('\n')
    except FileNotFoundError:
        return
    out, skip, section = [], False, None
    for line in lines:
        m = re.match(r'^([a-z_-]+):\s*$', line)
        if m:
            section, skip = m.group(1), False
        key = re.match(r'^  ([A-Za-z0-9_.-]+):\s*(.*)$', line)
        if key and section == 'services':
            skip = bool(PAT.match(key.group(1)))
        elif key and section == 'volumes' and drop_volumes:
            skip = bool(PAT.match(key.group(1)))
        elif line and not line.startswith(' ') and not m:
            skip = False
        if not skip:
            out.append(line)
    text = '\n'.join(out)
    text = re.sub(r'(?m)^#  1\. Minimal.*?(?=^#\n# Configuration)', USAGE, text, flags=re.S)
    text = re.sub(r'(?m)^      (sysbench-ps|mongo|mysql|valkey):\n        condition: [a-z_]+\n(        required: false\n)?', '', text)
    text = re.sub(r'(?m)^\s*pfw-admin add (mysql|mongodb|valkey|proxysql).*\n', '', text)
    text = re.sub(r'(?m)(^[ ]*#[^\n]*\n)+', lambda m: '' if re.search(r'(?i)mysql|mongo|valkey|sysbench', m.group(0)) else m.group(0), text)
    text = re.sub(r'(?m)^.*test_db_mysql.*\n', '', text)
    text = re.sub(r'\n{3,}', '\n\n', text)
    open(path, 'w').write(text)

for f in ('docker-compose.yml', 'agent/docker-compose.yml'):
    strip(f, True)
