<?php

// Salin ke config/cors.php pada proyek Laravel (hasil Modul 5), lalu jalankan:
//   php artisan config:clear
// File ini dibuat dari langkah 1 Modul 9. Proyek Laravel tidak ada dalam zip
// yang diunggah, jadi bagian ini belum diuji di sini.

return [
    'paths' => ['api/*'],
    'allowed_methods' => ['*'],
    'allowed_origins' => ['http://localhost:5173'],
    'allowed_origins_patterns' => [],
    'allowed_headers' => ['*'],
    'exposed_headers' => [],
    'max_age' => 0,
    'supports_credentials' => false,
];
