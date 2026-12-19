# WlanGroupOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Clone** | Pointer to **bool** | Whether it is cloned. true: cloned; false: not cloned. | [optional] 
**ClonedWlanId** | Pointer to **string** | Cloned WLAN Group ID | [optional] 
**Id** | Pointer to **string** | WLAN group ID | [optional] 
**Name** | Pointer to **string** | WLAN group name should contain 1 to 128 characters. | [optional] 
**Primary** | Pointer to **bool** | Whether it is the default WLAN group. true: default WLAN group; false: non-default WLAN group. | [optional] 
**Resource** | Pointer to **int32** | Resource. 0 is new created, 1 is from template, 2 is override template. | [optional] 
**Site** | Pointer to **string** | Site ID | [optional] 
**WlanId** | Pointer to **string** | WLAN group ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | [optional] 

## Methods

### NewWlanGroupOpenApiVO

`func NewWlanGroupOpenApiVO() *WlanGroupOpenApiVO`

NewWlanGroupOpenApiVO instantiates a new WlanGroupOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWlanGroupOpenApiVOWithDefaults

`func NewWlanGroupOpenApiVOWithDefaults() *WlanGroupOpenApiVO`

NewWlanGroupOpenApiVOWithDefaults instantiates a new WlanGroupOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClone

`func (o *WlanGroupOpenApiVO) GetClone() bool`

GetClone returns the Clone field if non-nil, zero value otherwise.

### GetCloneOk

`func (o *WlanGroupOpenApiVO) GetCloneOk() (*bool, bool)`

GetCloneOk returns a tuple with the Clone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClone

`func (o *WlanGroupOpenApiVO) SetClone(v bool)`

SetClone sets Clone field to given value.

### HasClone

`func (o *WlanGroupOpenApiVO) HasClone() bool`

HasClone returns a boolean if a field has been set.

### GetClonedWlanId

`func (o *WlanGroupOpenApiVO) GetClonedWlanId() string`

GetClonedWlanId returns the ClonedWlanId field if non-nil, zero value otherwise.

### GetClonedWlanIdOk

`func (o *WlanGroupOpenApiVO) GetClonedWlanIdOk() (*string, bool)`

GetClonedWlanIdOk returns a tuple with the ClonedWlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClonedWlanId

`func (o *WlanGroupOpenApiVO) SetClonedWlanId(v string)`

SetClonedWlanId sets ClonedWlanId field to given value.

### HasClonedWlanId

`func (o *WlanGroupOpenApiVO) HasClonedWlanId() bool`

HasClonedWlanId returns a boolean if a field has been set.

### GetId

`func (o *WlanGroupOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WlanGroupOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WlanGroupOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WlanGroupOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *WlanGroupOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WlanGroupOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WlanGroupOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WlanGroupOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPrimary

`func (o *WlanGroupOpenApiVO) GetPrimary() bool`

GetPrimary returns the Primary field if non-nil, zero value otherwise.

### GetPrimaryOk

`func (o *WlanGroupOpenApiVO) GetPrimaryOk() (*bool, bool)`

GetPrimaryOk returns a tuple with the Primary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimary

`func (o *WlanGroupOpenApiVO) SetPrimary(v bool)`

SetPrimary sets Primary field to given value.

### HasPrimary

`func (o *WlanGroupOpenApiVO) HasPrimary() bool`

HasPrimary returns a boolean if a field has been set.

### GetResource

`func (o *WlanGroupOpenApiVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *WlanGroupOpenApiVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *WlanGroupOpenApiVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *WlanGroupOpenApiVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetSite

`func (o *WlanGroupOpenApiVO) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *WlanGroupOpenApiVO) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *WlanGroupOpenApiVO) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *WlanGroupOpenApiVO) HasSite() bool`

HasSite returns a boolean if a field has been set.

### GetWlanId

`func (o *WlanGroupOpenApiVO) GetWlanId() string`

GetWlanId returns the WlanId field if non-nil, zero value otherwise.

### GetWlanIdOk

`func (o *WlanGroupOpenApiVO) GetWlanIdOk() (*string, bool)`

GetWlanIdOk returns a tuple with the WlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWlanId

`func (o *WlanGroupOpenApiVO) SetWlanId(v string)`

SetWlanId sets WlanId field to given value.

### HasWlanId

`func (o *WlanGroupOpenApiVO) HasWlanId() bool`

HasWlanId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


