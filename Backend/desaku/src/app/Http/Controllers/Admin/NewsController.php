<?php

namespace App\Http\Controllers\Admin;

use App\Enums\NewsCategory;
use App\Enums\NotifType;
use App\Http\Controllers\Controller;
use App\Models\ActivityLog;
use App\Models\News;
use App\Services\NotificationService;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;

class NewsController extends Controller
{
    public function index()
    {
        $items = News::with('author')->orderByDesc('published_at')->paginate(15);

        return view('admin.news.index', compact('items'));
    }

    public function create()
    {
        return view('admin.news.form', ['item' => new News(['category' => NewsCategory::Berita, 'published_at' => now()])]);
    }

    public function store(Request $request, NotificationService $notifications)
    {
        $data = $this->validated($request);
        $data['author_id'] = $request->user()->id;
        if ($request->hasFile('image')) {
            $data['image_path'] = $request->file('image')->store('news', 'public');
        }
        unset($data['image']);

        $item = News::create($data);
        ActivityLog::record($request->user(), 'news_created', "Menerbitkan {$item->category->label()}: {$item->title}", $item);

        // Pengumuman langsung diberitahukan ke seluruh warga
        if ($item->category === NewsCategory::Pengumuman && $item->published_at->lte(now())) {
            $notifications->broadcast(NotifType::News, "Pengumuman: {$item->title}", strtok($item->body, "\n"), (string) $item->id);
        }

        return redirect()->route('admin.news.index')->with('success', 'Berhasil diterbitkan.');
    }

    public function edit(News $news)
    {
        return view('admin.news.form', ['item' => $news]);
    }

    public function update(Request $request, News $news)
    {
        $data = $this->validated($request);
        if ($request->hasFile('image')) {
            if ($news->image_path) {
                Storage::disk('public')->delete($news->image_path);
            }
            $data['image_path'] = $request->file('image')->store('news', 'public');
        }
        unset($data['image']);

        $news->update($data);
        ActivityLog::record($request->user(), 'news_updated', "Mengubah berita: {$news->title}", $news);

        return redirect()->route('admin.news.index')->with('success', 'Perubahan disimpan.');
    }

    public function destroy(Request $request, News $news)
    {
        ActivityLog::record($request->user(), 'news_deleted', "Menghapus berita: {$news->title}");
        if ($news->image_path) {
            Storage::disk('public')->delete($news->image_path);
        }
        $news->delete();

        return redirect()->route('admin.news.index')->with('success', 'Dihapus.');
    }

    private function validated(Request $request): array
    {
        return $request->validate([
            'title' => ['required', 'string', 'max:200'],
            'body' => ['required', 'string', 'max:20000'],
            'category' => ['required', Rule::enum(NewsCategory::class)],
            'published_at' => ['required', 'date'],
            'image' => ['nullable', 'image', 'mimes:jpg,jpeg,png', 'max:5120'],
        ]);
    }
}
