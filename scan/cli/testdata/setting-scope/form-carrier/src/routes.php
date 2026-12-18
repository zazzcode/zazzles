<?php
$app = new Router();
$app->get("/hello/{name}", function ($request, $response, $args) {
  return $response->write($args["name"]);
});
