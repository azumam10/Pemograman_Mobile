<?php

namespace App\Http\Controllers\Admin;

use App\Enums\UserRole;
use App\Enums\VerificationStatus;
use App\Exceptions\BusinessRuleException;
use App\Http\Controllers\Controller;
use App\Models\ActivityLog;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;

/** FR-28: kelola akun admin dengan peran berbeda. */
class AdminUserController extends Controller
{
    public function index()
    {
        return view('admin.admins.index', ['admins' => User::where('role', '!=', UserRole::Resident->value)->orderBy('name')->get()]);
    }

    public function create()
    {
        return view('admin.admins.form');
    }

    public function store(Request $request)
    {
        $data = $request->validate([
            'name' => ['required', 'string', 'max:100'],
            'email' => ['required', 'email', 'max:150', Rule::unique('users', 'email')],
            'password' => ['required', 'string', 'min:8', 'max:100'],
            'role' => ['required', Rule::in([UserRole::Admin->value, UserRole::ContentAdmin->value])],
        ]);

        $admin = User::create($data + ['verification_status' => VerificationStatus::Verified]);
        ActivityLog::record($request->user(), 'admin_created', "Membuat akun {$admin->role->label()}: {$admin->email}", $admin);

        return redirect()->route('admin.admins.index')->with('success', 'Akun admin dibuat.');
    }

    public function destroy(Request $request, User $admin)
    {
        if ($admin->id === $request->user()->id) {
            throw new BusinessRuleException('Anda tidak dapat menghapus akun Anda sendiri.');
        }
        abort_if($admin->isResident(), 404);

        ActivityLog::record($request->user(), 'admin_deleted', "Menghapus akun admin {$admin->email}");
        $admin->tokens()->delete();
        $admin->delete();

        return redirect()->route('admin.admins.index')->with('success', 'Akun admin dihapus.');
    }
}
