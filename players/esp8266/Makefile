# Host tests for lib/auboo_core (no Arduino, no PlatformIO needed): make test
CXX ?= g++
CXXFLAGS ?= -std=c++17 -Wall -Wextra -Werror -O1
SRC := $(wildcard lib/auboo_core/*.cpp) $(wildcard test/*.cpp)

.PHONY: test clean
test: build/tests
	./build/tests

build/tests: $(SRC) $(wildcard lib/auboo_core/*.h) $(wildcard test/*.h)
	@mkdir -p build
	$(CXX) $(CXXFLAGS) -Ilib/auboo_core -isystem test/vendor $(SRC) -o $@

clean:
	rm -rf build
