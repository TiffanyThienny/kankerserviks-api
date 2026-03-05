CREATE DATABASE kankerserviks;

USE kankerserviks;

CREATE TABLE roles (
    role_id INT AUTO_INCREMENT PRIMARY KEY,
    role_name VARCHAR(50) NOT NULL
);

CREATE TABLE users (
    user_id INT AUTO_INCREMENT PRIMARY KEY,
    role_id INT,
    name VARCHAR(100),
    birth_date DATE,
    address TEXT,
    phone VARCHAR(20),
    token VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(role_id)
);

CREATE TABLE doctors (
    doctor_id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    specialization VARCHAR(100),
    license_number VARCHAR(50),
    FOREIGN KEY (user_id) REFERENCES users(user_id)
);

CREATE TABLE patients (
    patient_id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    medical_history TEXT,
    FOREIGN KEY (user_id) REFERENCES users(user_id)
);

CREATE TABLE medical_records (
    record_id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    department VARCHAR(100),
    FOREIGN KEY (user_id) REFERENCES users(user_id)
);

CREATE TABLE ct_scans (
    scan_id INT AUTO_INCREMENT PRIMARY KEY,
    patient_id INT,
    record_id INT,
    scan_image VARCHAR(255),
    ai_result TEXT,
    scan_date DATE,
    status VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (patient_id) REFERENCES patients(patient_id),
    FOREIGN KEY (record_id) REFERENCES medical_records(record_id)
);

CREATE TABLE diagnosis (
    diagnosis_id INT AUTO_INCREMENT PRIMARY KEY,
    scan_id INT,
    doctor_id INT,
    diagnosis_result TEXT,
    doctor_notes TEXT,
    approved_at DATETIME,
    FOREIGN KEY (scan_id) REFERENCES ct_scans(scan_id),
    FOREIGN KEY (doctor_id) REFERENCES doctors(doctor_id)
);

