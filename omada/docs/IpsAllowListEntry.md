# IpsAllowListEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Direction** | Pointer to **int32** | The location of the target that can trigger the threat, direction should be a value as follows:0: both 1: source, 2: destination. | [optional] 
**Id** | Pointer to **string** | block list entry id. | [optional] 
**TrafficSource** | Pointer to **string** | Exempt the category of objects (trafficSource) that can trigger the threat, 0:IP Address 1:Network 2:Subnet. | [optional] 
**TrafficType** | Pointer to **int32** | Exempt the category of objects (targets) that can trigger the threat, trafficType should be a value as follows: 0: IP Address, 1: Network, 2: Subnet. | [optional] 

## Methods

### NewIpsAllowListEntry

`func NewIpsAllowListEntry() *IpsAllowListEntry`

NewIpsAllowListEntry instantiates a new IpsAllowListEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIpsAllowListEntryWithDefaults

`func NewIpsAllowListEntryWithDefaults() *IpsAllowListEntry`

NewIpsAllowListEntryWithDefaults instantiates a new IpsAllowListEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDirection

`func (o *IpsAllowListEntry) GetDirection() int32`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *IpsAllowListEntry) GetDirectionOk() (*int32, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *IpsAllowListEntry) SetDirection(v int32)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *IpsAllowListEntry) HasDirection() bool`

HasDirection returns a boolean if a field has been set.

### GetId

`func (o *IpsAllowListEntry) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IpsAllowListEntry) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IpsAllowListEntry) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *IpsAllowListEntry) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTrafficSource

`func (o *IpsAllowListEntry) GetTrafficSource() string`

GetTrafficSource returns the TrafficSource field if non-nil, zero value otherwise.

### GetTrafficSourceOk

`func (o *IpsAllowListEntry) GetTrafficSourceOk() (*string, bool)`

GetTrafficSourceOk returns a tuple with the TrafficSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrafficSource

`func (o *IpsAllowListEntry) SetTrafficSource(v string)`

SetTrafficSource sets TrafficSource field to given value.

### HasTrafficSource

`func (o *IpsAllowListEntry) HasTrafficSource() bool`

HasTrafficSource returns a boolean if a field has been set.

### GetTrafficType

`func (o *IpsAllowListEntry) GetTrafficType() int32`

GetTrafficType returns the TrafficType field if non-nil, zero value otherwise.

### GetTrafficTypeOk

`func (o *IpsAllowListEntry) GetTrafficTypeOk() (*int32, bool)`

GetTrafficTypeOk returns a tuple with the TrafficType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrafficType

`func (o *IpsAllowListEntry) SetTrafficType(v int32)`

SetTrafficType sets TrafficType field to given value.

### HasTrafficType

`func (o *IpsAllowListEntry) HasTrafficType() bool`

HasTrafficType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


