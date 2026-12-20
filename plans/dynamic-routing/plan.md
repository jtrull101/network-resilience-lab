# Generate routing configurations from the topology

JSON replay installs static routes. FRR runs in a separate fixed lab.

- [ ] Compile link costs and peer relationships into FRR configurations for the declared nodes.
- [ ] Observe learned routes during carrier loss and silent loss with the link still up.
- [ ] Verify OSPF and eBGP change paths without injected static routes and reconverge after repair.
