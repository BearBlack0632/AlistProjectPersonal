import sqlite3, json

conn = sqlite3.connect(r'e:\BK_office_space\WorkSpace\AlistProjectPersonal\alist\data\data.db')
c = conn.cursor()
c.execute('SELECT addition FROM x_storages WHERE id=1')
data = json.loads(c.fetchone()[0])

old_path = data.get('root_folder_path')
data['root_folder_path'] = '/BK OFFICE'
print(f'Old path: {old_path}')
print(f'New path: /BK OFFICE')

c.execute('UPDATE x_storages SET addition=? WHERE id=1', (json.dumps(data, ensure_ascii=False),))
conn.commit()
conn.close()
print('Updated successfully.')
