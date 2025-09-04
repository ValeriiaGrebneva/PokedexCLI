package main

import "net/http"

func get_request(link string) (*http.Response, error) {
	resp, err := http.Get(link)
	return resp, err
} 