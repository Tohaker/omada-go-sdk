# GatewayPortDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownlinkList** | Pointer to [**[]OsgDownLink**](OsgDownLink.md) | Osg downlink device list | [optional] 
**PortDetails** | Pointer to [**[]GatewayPortDetail**](GatewayPortDetail.md) | Port details | [optional] 

## Methods

### NewGatewayPortDetails

`func NewGatewayPortDetails() *GatewayPortDetails`

NewGatewayPortDetails instantiates a new GatewayPortDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayPortDetailsWithDefaults

`func NewGatewayPortDetailsWithDefaults() *GatewayPortDetails`

NewGatewayPortDetailsWithDefaults instantiates a new GatewayPortDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownlinkList

`func (o *GatewayPortDetails) GetDownlinkList() []OsgDownLink`

GetDownlinkList returns the DownlinkList field if non-nil, zero value otherwise.

### GetDownlinkListOk

`func (o *GatewayPortDetails) GetDownlinkListOk() (*[]OsgDownLink, bool)`

GetDownlinkListOk returns a tuple with the DownlinkList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownlinkList

`func (o *GatewayPortDetails) SetDownlinkList(v []OsgDownLink)`

SetDownlinkList sets DownlinkList field to given value.

### HasDownlinkList

`func (o *GatewayPortDetails) HasDownlinkList() bool`

HasDownlinkList returns a boolean if a field has been set.

### GetPortDetails

`func (o *GatewayPortDetails) GetPortDetails() []GatewayPortDetail`

GetPortDetails returns the PortDetails field if non-nil, zero value otherwise.

### GetPortDetailsOk

`func (o *GatewayPortDetails) GetPortDetailsOk() (*[]GatewayPortDetail, bool)`

GetPortDetailsOk returns a tuple with the PortDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortDetails

`func (o *GatewayPortDetails) SetPortDetails(v []GatewayPortDetail)`

SetPortDetails sets PortDetails field to given value.

### HasPortDetails

`func (o *GatewayPortDetails) HasPortDetails() bool`

HasPortDetails returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


