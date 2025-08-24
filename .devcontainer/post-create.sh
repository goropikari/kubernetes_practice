#!/bin/bash

grep -qxF 'alias k=kubectl' ~/.bashrc || echo 'alias k=kubectl' >> ~/.bashrc
helm plugin install https://github.com/databus23/helm-diff
