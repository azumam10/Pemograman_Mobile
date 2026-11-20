<?php

namespace App\Exceptions;

use Exception;
use Illuminate\Http\Request;

/** Pelanggaran aturan bisnis (kuota penuh, pengajuan ganda, dll). */
class BusinessRuleException extends Exception
{
    public function __construct(string $message, public int $status = 422)
    {
        parent::__construct($message);
    }

    public function render(Request $request)
    {
        if ($request->expectsJson() || $request->is('api/*')) {
            return response()->json(['message' => $this->getMessage()], $this->status);
        }

        return back()->withInput()->with('error', $this->getMessage());
    }
}
