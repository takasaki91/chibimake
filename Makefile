app: main.o
	touch app
	echo "Linked app"

main.o: main.c utils.h
	touch main.o
	echo "Compiled main.o"