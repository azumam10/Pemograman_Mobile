<?php

namespace App\Enums;

enum NotifType: string
{
    case Activity = 'activity';
    case Aid = 'aid';
    case News = 'news';
    case Account = 'account';
}
