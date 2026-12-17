<?php
namespace Jobs;
function onMessage(array $message): void {
  echo $message["body"];
}
