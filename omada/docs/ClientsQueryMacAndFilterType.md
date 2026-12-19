# ClientsQueryMacAndFilterType

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FilterType** | Pointer to **string** | Filter query parameters, support field filter client group type. 0: except ipc; 1: just ipc; 0,1: all client. | [optional] 
**Mac** | Pointer to **string** | Device MAC address. | [optional] 

## Methods

### NewClientsQueryMacAndFilterType

`func NewClientsQueryMacAndFilterType() *ClientsQueryMacAndFilterType`

NewClientsQueryMacAndFilterType instantiates a new ClientsQueryMacAndFilterType object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientsQueryMacAndFilterTypeWithDefaults

`func NewClientsQueryMacAndFilterTypeWithDefaults() *ClientsQueryMacAndFilterType`

NewClientsQueryMacAndFilterTypeWithDefaults instantiates a new ClientsQueryMacAndFilterType object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilterType

`func (o *ClientsQueryMacAndFilterType) GetFilterType() string`

GetFilterType returns the FilterType field if non-nil, zero value otherwise.

### GetFilterTypeOk

`func (o *ClientsQueryMacAndFilterType) GetFilterTypeOk() (*string, bool)`

GetFilterTypeOk returns a tuple with the FilterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterType

`func (o *ClientsQueryMacAndFilterType) SetFilterType(v string)`

SetFilterType sets FilterType field to given value.

### HasFilterType

`func (o *ClientsQueryMacAndFilterType) HasFilterType() bool`

HasFilterType returns a boolean if a field has been set.

### GetMac

`func (o *ClientsQueryMacAndFilterType) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ClientsQueryMacAndFilterType) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ClientsQueryMacAndFilterType) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ClientsQueryMacAndFilterType) HasMac() bool`

HasMac returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


