API ini menyediakan endpoint untuk menambahkan data dan melihat data seperti:
- Users
- Doctors
- Patients
- Medical Records
- CT Scans
- Diagnosis

Namun disini yang dicontohkan hanya data users

Cara menjalankan project : 
1. Clone repository
    git clone https://github.com/thienny/kankerserviks-api.git
2. Masuk ke folder project
    cd kankerserviks-api
3. Install dependency
    go mod tidy
4. Jalankan server
    go run .

Server berjalan di : http://localhost:8080

Cara Setup Database : 
- Import file berikut ke MySQL / phpMyAdmin: project.sql
- Nama Database : kankerserviks

API Documentation : 
1. link / cara pemanggilan
Post : POST /users
Full url : POST http://localhost:8080/users

Get : GET /users
Full url : GET http://localhost:8080/users 

2. parameter / ketentuan parameter
Contoh : tabel users

Parameter users
|  Parameter |  Type  |     Description    |
|------------|--------|--------------------|
| role_id    | integer| ID role user       |
| name       | string | Nama user          |
| birth_date | date   | Tanggal lahir user |
| address    | string | Alamat user        |
| phone      | string | Nomor telepon user |
| token      | string | Token login user   |

Example Request

```json
{
 "role_id":1,
 "name":"Admin",
 "birth_date":"1990-01-01",
 "address":"Malang",
 "phone":"081111111",
 "token":"admintoken"
}

contoh penggunaan API menggunakan postman 
![POST/User](docs/gambar1.png)
![GET/User](docs/gambar2.png)
![Bukti GET/User](docs/gambar3.png)
![Screnshoot users table ](docs/gambar4.png)
