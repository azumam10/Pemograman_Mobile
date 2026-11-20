<?php

namespace App\Http\Controllers\Api\V1;

use App\Enums\NewsCategory;
use App\Http\Controllers\Controller;
use App\Http\Resources\NewsResource;
use App\Models\News;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class NewsController extends Controller
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $request->validate(['category' => ['nullable', 'in:'.implode(',', array_column(NewsCategory::cases(), 'value'))]]);

        $news = News::with('author')
            ->where('published_at', '<=', now())
            ->when($request->category, fn ($q, $c) => $q->where('category', $c))
            ->orderByDesc('published_at')
            ->paginate(20);

        return NewsResource::collection($news);
    }

    public function show(News $news): NewsResource
    {
        abort_if($news->published_at->isFuture(), 404);

        return new NewsResource($news->load('author'));
    }
}
