import sqlite3, json, urllib.request, sys

conn = sqlite3.connect(r'e:\BK_office_space\WorkSpace\AlistProjectPersonal\alist\data\data.db')
c = conn.cursor()
c.execute('SELECT addition FROM x_storages WHERE id=1')
data = json.loads(c.fetchone()[0])
conn.close()

token = data['AccessToken']
url = f'https://pan.baidu.com/rest/2.0/xpan/file?method=list&dir=/&limit=50&access_token={token}'
req = urllib.request.Request(url, headers={'User-Agent': 'pan.baidu.com'})
resp = urllib.request.urlopen(req, timeout=10)
result = json.loads(resp.read())

if result.get('errno') == 0:
    items = result.get('list', [])
    # Write to file for proper encoding
    with open(r'e:\BK_office_space\WorkSpace\AlistProjectPersonal\.scratch\baidu_dirs.txt', 'w', encoding='utf-8') as f:
        f.write('百度网盘根目录内容：\n\n')
        for i in items:
            name = i.get('server_filename', '')
            is_dir = 'DIR' if i.get('isdir') else 'FILE'
            f.write(f'[{is_dir}] {name}\n')
    print('Written to .scratch/baidu_dirs.txt')
else:
    print(f'Error: {result}')
