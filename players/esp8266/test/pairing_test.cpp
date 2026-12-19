#include <doctest.h>
#include "fakes.h"
#include "pairing.h"

using S = PairingFlow::State;

TEST_CASE("a stored token means paired, without asking the service") {
  FakeService svc;
  FakeTokens tokens;
  tokens.token = "saved";
  PairingFlow flow(svc, tokens, "Auboo Monster 3F2A");
  CHECK(flow.tick(0) == S::Paired);
  CHECK(svc.starts == 0);
}

TEST_CASE("pairing shows the code and polls no faster than the interval") {
  FakeService svc;
  FakeTokens tokens;
  PairingFlow flow(svc, tokens, "Auboo Monster 3F2A");
  CHECK(flow.tick(0) == S::ShowingCode);
  CHECK(flow.userCode() == "KDTW-MBQZ");
  flow.tick(4999);
  CHECK(svc.polls == 0);
  svc.pollReplies = {Call::Ok};
  CHECK(flow.tick(5000) == S::Paired);
  CHECK(svc.polls == 1);
  CHECK(tokens.token == "tok");
  CHECK(flow.listener() == "Rudy");
}

TEST_CASE("slow_down adds 5 s to the interval") {
  FakeService svc;
  FakeTokens tokens;
  PairingFlow flow(svc, tokens, "x");
  flow.tick(0);
  svc.pollReplies = {Call::SlowDown};
  flow.tick(5000);
  flow.tick(14999);
  CHECK(svc.polls == 1);
  flow.tick(15000);
  CHECK(svc.polls == 2);
}

TEST_CASE("an expired request starts a new one with a new code") {
  FakeService svc;
  FakeTokens tokens;
  PairingFlow flow(svc, tokens, "x");
  flow.tick(0);
  svc.pollReplies = {Call::Expired};
  svc.nextCode = "NEWC-ODE2";
  CHECK(flow.tick(5000) == S::ShowingCode);
  CHECK(svc.starts == 2);
  CHECK(flow.userCode() == "NEWC-ODE2");
}

TEST_CASE("a failed request retries after 10 s") {
  FakeService svc;
  FakeTokens tokens;
  svc.startReply = Call::Failed;
  PairingFlow flow(svc, tokens, "x");
  CHECK(flow.tick(0) == S::Error);
  flow.tick(9999);
  CHECK(svc.starts == 1);
  svc.startReply = Call::Ok;
  CHECK(flow.tick(10000) == S::ShowingCode);
}

TEST_CASE("unauthorized forgets the token and pairs again") {
  FakeService svc;
  FakeTokens tokens;
  tokens.token = "revoked";
  PairingFlow flow(svc, tokens, "x");
  CHECK(flow.tick(0) == S::Paired);
  flow.onUnauthorized();
  CHECK(tokens.token.empty());
  CHECK(flow.tick(100) == S::ShowingCode);
}
