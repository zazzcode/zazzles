# What Java itself says

`javaorder.json`: the order in which Java 25 walks 60 hash sets of numbers, and the hash of 11
texts. `JavaOrder.java.txt` printed them in the image `maven:3.9.12-eclipse-temurin-25`, without
network. Maven's resolver walks such sets when artifacts need each other in a circle, and the order
decides which one it settles first. `TestHashSetWalksAsJavas` compares.
