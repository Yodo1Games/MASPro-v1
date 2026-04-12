// Package example is a REFERENCE adapter showing the team how to implement a
// custom bidder in the maspro/ extension directory.
//
// To create a real adapter, copy this directory (e.g. `maspro/adapters/yodo1/`)
// and follow the steps in maspro/README.md.
//
// DO NOT register this example in production — it exists for documentation only.
package example

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/prebid/openrtb/v20/openrtb2"
	"github.com/prebid/prebid-server/v4/adapters"
	"github.com/prebid/prebid-server/v4/config"
	"github.com/prebid/prebid-server/v4/errortypes"
	"github.com/prebid/prebid-server/v4/openrtb_ext"
	"github.com/prebid/prebid-server/v4/util/jsonutil"
)

type adapter struct {
	endpoint string
}

// Builder creates a new instance of the example adapter.
// This signature MUST match adapters.Builder:
//
//	func(openrtb_ext.BidderName, config.Adapter, config.Server) (adapters.Bidder, error)
func Builder(bidderName openrtb_ext.BidderName, config config.Adapter, server config.Server) (adapters.Bidder, error) {
	return &adapter{
		endpoint: config.Endpoint,
	}, nil
}

// MakeRequests builds the HTTP requests that Prebid Server will send to the
// demand partner's endpoint. For a simple bidder this is usually one POST
// request with the full OpenRTB payload.
func (a *adapter) MakeRequests(request *openrtb2.BidRequest, reqInfo *adapters.ExtraRequestInfo) ([]*adapters.RequestData, []error) {
	body, err := json.Marshal(request)
	if err != nil {
		return nil, []error{err}
	}

	return []*adapters.RequestData{{
		Method: http.MethodPost,
		Uri:    a.endpoint,
		Body:   body,
		Headers: http.Header{
			"Content-Type": {"application/json;charset=utf-8"},
			"Accept":       {"application/json"},
		},
		ImpIDs: openrtb_ext.GetImpIDs(request.Imp),
	}}, nil
}

// MakeBids parses the demand partner's HTTP response into typed bids that
// Prebid Server can include in the auction.
func (a *adapter) MakeBids(
	internalRequest *openrtb2.BidRequest,
	externalRequest *adapters.RequestData,
	response *adapters.ResponseData,
) (*adapters.BidderResponse, []error) {

	if response.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if response.StatusCode == http.StatusBadRequest {
		return nil, []error{&errortypes.BadInput{
			Message: fmt.Sprintf("Unexpected status code: %d.", response.StatusCode),
		}}
	}
	if response.StatusCode != http.StatusOK {
		return nil, []error{&errortypes.BadServerResponse{
			Message: fmt.Sprintf("Unexpected status code: %d.", response.StatusCode),
		}}
	}

	var bidResp openrtb2.BidResponse
	if err := jsonutil.Unmarshal(response.Body, &bidResp); err != nil {
		return nil, []error{err}
	}

	bidResponse := adapters.NewBidderResponse()
	var errs []error

	for _, seatBid := range bidResp.SeatBid {
		for i := range seatBid.Bid {
			bidType, err := resolveMediaType(seatBid.Bid[i], internalRequest.Imp)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			bidResponse.Bids = append(bidResponse.Bids, &adapters.TypedBid{
				Bid:     &seatBid.Bid[i],
				BidType: bidType,
			})
		}
	}
	return bidResponse, errs
}

// resolveMediaType determines the bid type by matching the bid's ImpID to the
// original impression's media types.
func resolveMediaType(bid openrtb2.Bid, imps []openrtb2.Imp) (openrtb_ext.BidType, error) {
	for _, imp := range imps {
		if imp.ID == bid.ImpID {
			if imp.Banner != nil {
				return openrtb_ext.BidTypeBanner, nil
			}
			if imp.Video != nil {
				return openrtb_ext.BidTypeVideo, nil
			}
			if imp.Native != nil {
				return openrtb_ext.BidTypeNative, nil
			}
		}
	}
	return "", fmt.Errorf("unrecognized imp id: %s", bid.ImpID)
}
