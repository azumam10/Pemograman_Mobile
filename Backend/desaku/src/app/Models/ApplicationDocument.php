<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class ApplicationDocument extends Model
{
    protected $fillable = ['aid_application_id', 'label', 'original_name', 'path', 'mime', 'size'];
}
