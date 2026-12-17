<?php
namespace Blog\Controller;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\Routing\Attribute\Route;
class PostController {
  #[Route('/posts', methods: ['POST'])]
  public function create(Request $request): Response { return new Response((string) $request->request->get('title')); }
  #[Route('/posts/latest')]
  public function latest(): Response { return new Response('latest'); }
}
